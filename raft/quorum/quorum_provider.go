package quorum

type QuorumProvider interface {
	Register() error
	Reserve() (bool, error)
	Release() error
	IsReserved() bool
}

// BiasedQuorumProvider is a QuorumProvider that always favors a specific node ID.
type BiasedQuorumProvider struct {
	Id       string
	reserved bool
}

var QuorumProviderInstance QuorumProvider

func IsQuorumDeviceReserved() bool {
	return QuorumProviderInstance.IsReserved()
}

func NewBiasedQuorumProvider(id string) QuorumProvider {
	QuorumProviderInstance = &BiasedQuorumProvider{
		Id:       id,
		reserved: false,
	}
	return QuorumProviderInstance
}

func (b *BiasedQuorumProvider) Register() error {
	return nil
}

func (n *BiasedQuorumProvider) Reserve() (bool, error) {
	n.reserved = true
	return true, nil
}

func (n *BiasedQuorumProvider) Release() error {
	n.reserved = false
	return nil
}

func (n *BiasedQuorumProvider) IsReserved() bool {
	return n.reserved
}
