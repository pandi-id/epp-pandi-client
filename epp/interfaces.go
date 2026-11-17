package epp

import (
	"context"

	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// EPPClient defines the interface for EPP protocol operations.
// This interface enables mocking in tests and provides a contract for EPP implementations.
type EPPClient interface {
	Connect(addr string) ([]byte, error)
	Close() error
	IsConnected() bool
	Login(ctx context.Context, username, password string) ([]byte, error)
	Logout(ctx context.Context) ([]byte, error)
	Send(ctx context.Context, data []byte) ([]byte, error)
	SendWithRetry(ctx context.Context, data []byte) ([]byte, error)
	Hello(ctx context.Context) ([]byte, error)
}

// DomainOperations defines EPP domain management operations.
type DomainOperations interface {
	CheckDomain(ctx context.Context, domain *frames.DomainCheckType) ([]byte, error)
	InfoDomain(ctx context.Context, domain *frames.DomainInfoType) ([]byte, error)
	CreateDomain(ctx context.Context, domain *frames.DomainCreateType) ([]byte, error)
	UpdateDomain(ctx context.Context, domain *frames.DomainUpdateType) ([]byte, error)
	RenewDomain(ctx context.Context, domain *frames.DomainRenewType) ([]byte, error)
	DeleteDomain(ctx context.Context, domain *frames.DomainDeleteType) ([]byte, error)
	TransferDomain(ctx context.Context, domain *frames.DomainTransferTypeCommand) ([]byte, error)
	RestoreDomain(ctx context.Context, domain *frames.DomainRestoreType) ([]byte, error)
	RestoreReportDomain(ctx context.Context, domain *frames.DomainRestoreReportType) ([]byte, error)
}

// ContactOperations defines EPP contact management operations.
type ContactOperations interface {
	CheckContact(ctx context.Context, contact *frames.ContactCheckType) ([]byte, error)
	InfoContact(ctx context.Context, contact *frames.ContactInfoType) ([]byte, error)
	CreateContact(ctx context.Context, contact *frames.ContactCreateType) ([]byte, error)
	UpdateContact(ctx context.Context, contact *frames.ContactUpdateType) ([]byte, error)
	DeleteContact(ctx context.Context, contact *frames.ContactDeleteType) ([]byte, error)
	TransferContact(ctx context.Context, contact *frames.ContactTransferType) ([]byte, error)
}

// HostOperations defines EPP host (nameserver) management operations.
type HostOperations interface {
	CheckHost(ctx context.Context, host *frames.HostCheckType) ([]byte, error)
	InfoHost(ctx context.Context, host *frames.HostInfoType) ([]byte, error)
	CreateHost(ctx context.Context, host *frames.HostCreateType) ([]byte, error)
	UpdateHost(ctx context.Context, host *frames.HostUpdateType) ([]byte, error)
	DeleteHost(ctx context.Context, host *frames.HostDeleteType) ([]byte, error)
}

// PollOperations defines EPP message queue operations.
type PollOperations interface {
	Poll(ctx context.Context, data *frames.Poll) ([]byte, error)
}

// FullEPPClient combines all EPP operation interfaces into a single comprehensive interface.
type FullEPPClient interface {
	EPPClient
	DomainOperations
	ContactOperations
	HostOperations
	PollOperations
}
