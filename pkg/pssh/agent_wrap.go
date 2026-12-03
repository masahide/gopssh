package pssh

import (
	"context"
	"crypto"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"

	"github.com/cenkalti/backoff/v7"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

type keyAgent struct {
	agent.ExtendedAgent
	authConn net.Conn
}

type connPools struct {
	sockFile  string
	limit     chan struct{}
	connPool  sync.Pool
	netDialer dialIface
}

type dialIface interface {
	Dial(network, address string) (net.Conn, error)
}
type netDial struct{}

func (n *netDial) Dial(network, address string) (net.Conn, error) { return net.Dial(network, address) }

func newNetDial() dialIface { return &netDial{} }

func newConnPools(socket string, n int) *connPools {
	cp := &connPools{
		netDialer: newNetDial(),
		sockFile:  socket,
	}
	cp.limit = make(chan struct{}, n)
	return cp
}

func (cp *connPools) newKeyAgent() (*keyAgent, error) {
	var ka keyAgent
	var err error
	ka.authConn, err = cp.dialSocket()
	if err != nil {
		return nil, fmt.Errorf("failed dial sockFile: %s, err:%w", cp.sockFile, err)
	}
	if ka.authConn == nil {
		return nil, fmt.Errorf("dial sockFile: %s authConn==null", cp.sockFile)
	}
	ka.ExtendedAgent = agent.NewClient(ka.authConn)
	return &ka, nil
}

func (cp *connPools) Get() (*keyAgent, error) {
	cp.limit <- struct{}{} // 空くまで待つ
	if pooled := cp.connPool.Get(); pooled != nil {
		return pooled.(*keyAgent), nil
	}
	ka, err := cp.newKeyAgent()
	if err != nil {
		<-cp.limit
		return nil, err
	}
	return ka, nil
}

func (cp *connPools) Put(ka *keyAgent) {
	if ka == nil {
		return
	}
	cp.connPool.Put(ka)
	<-cp.limit // 解放
}

func (cp *connPools) dialSocket() (net.Conn, error) {
	// https://stackoverflow.com/questions/30228482/golang-unix-socket-error-dial-resource-temporarily-unavailable
	authConn, err := backoff.Retry(context.Background(), func() (net.Conn, error) {
		conn, err := cp.netDialer.Dial("unix", cp.sockFile)
		if err != nil {
			if temporary, ok := err.(TemporaryError); !ok || !temporary.Temporary() {
				return conn, backoff.Permanent(err)
			}
		}
		return conn, err
	})
	if retryErr := backoff.AsRetryError(err); retryErr != nil {
		return authConn, retryErr.LastErr
	}
	return authConn, err
}

type agentClient struct {
	*connPools

	signers []ssh.Signer
	mu      sync.RWMutex
}

func newAgentClient(cp *connPools) agent.ExtendedAgent {
	return &agentClient{connPools: cp}
}

func (c *agentClient) RemoveAll() error {
	return errors.New("not implemented agentClient RemoveAll")
}

func (c *agentClient) Remove(key ssh.PublicKey) error {
	return errors.New("not implemented agentClient Remove")
}

func (c *agentClient) Lock(passphrase []byte) error {
	return errors.New("not implemented agentClient Lock")
}

func (c *agentClient) Unlock(passphrase []byte) error {
	return errors.New("not implemented agentClient Unlock")
}

// List returns the identities known to the agent.
func (c *agentClient) List() ([]*agent.Key, error) {
	ka, err := c.Get()
	if err != nil {
		return nil, err
	}
	defer c.Put(ka)
	return ka.List()
}

// Sign has the agent sign the data using a protocol 2 key as defined
// in [PROTOCOL.agent] section 2.6.2.
func (c *agentClient) Sign(key ssh.PublicKey, data []byte) (*ssh.Signature, error) {
	ka, err := c.Get()
	if err != nil {
		return nil, err
	}
	defer c.Put(ka)
	return ka.Sign(key, data)
}

func (c *agentClient) SignWithFlags(key ssh.PublicKey, data []byte, flags agent.SignatureFlags) (*ssh.Signature, error) {
	ka, err := c.Get()
	if err != nil {
		return nil, err
	}
	defer c.Put(ka)
	return ka.SignWithFlags(key, data, flags)
}

// Add adds a private key to the agent. If a certificate is given,
// that certificate is added instead as public key.
func (c *agentClient) Add(key agent.AddedKey) error {
	return errors.New("not implemented agentClient Add")
}

// Signers provides a callback for agentClient authentication.
func (c *agentClient) Signers() ([]ssh.Signer, error) {
	c.mu.RLock()
	res := c.signers
	c.mu.RUnlock()
	if res != nil {
		return res, nil
	}
	keys, err := c.List()
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	result := make([]ssh.Signer, len(keys))
	for i, k := range keys {
		result[i] = &agentKeyringSigner{c, k}
	}
	c.signers = result
	return result, nil
}

func (c *agentClient) Extension(extensionType string, contents []byte) ([]byte, error) {
	ka, err := c.Get()
	if err != nil {
		return nil, err
	}
	defer c.Put(ka)
	return ka.Extension(extensionType, contents)
}

type agentKeyringSigner struct {
	agent *agentClient
	pub   ssh.PublicKey
}

func (s *agentKeyringSigner) PublicKey() ssh.PublicKey {
	return s.pub
}

func (s *agentKeyringSigner) Sign(rand io.Reader, data []byte) (*ssh.Signature, error) {
	// The agent has its own entropy source, so the rand argument is ignored.
	return s.agent.Sign(s.pub, data)
}

func (s *agentKeyringSigner) SignWithOpts(rand io.Reader, data []byte, opts crypto.SignerOpts) (*ssh.Signature, error) {
	return nil, errors.New("not implemented agentKeyringSigner SignWithOpts")
}
