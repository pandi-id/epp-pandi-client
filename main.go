package main

import (
	"github.com/al0fayz/epp-pandi-client/examples"
)

func main() {
	// Test EPP connection with current configuration
	examples.TestConnection()

	// Uncomment below to run other examples after successful connection:
	// examples.ExampleSecureLogin()
	// examples.ExampleLogin()

	// Uncomment below for insecure testing (only with self-signed certs)
	// examples.ExampleInsecureLogin()

	/**
	-> Contact
	*/
	// examples.CheckContact()
	// examples.InfoContact()
	// examples.CreateContact()
	// examples.UpdateContact()
	// examples.DeleteContact()
	// examples.TransferContact()
	/**
	-> Domain
	*/
	// examples.CheckDomain()
	// examples.InfoDomain()
	// examples.InfoDomainDnssec()
	// examples.CreateDomain()
	// examples.CreateDomainDnssec()
	// examples.UpdateDomain()
	// examples.UpdateDomainDnssec()
	// examples.RenewDomain()
	// examples.DeleteDomain()
	// examples.TransferDomain()
	// examples.TransferDomainQuery()
	// examples.RestoreDomain()
	/**
	-> Host
	*/
	// examples.CheckHost()
	// examples.InfoHost()
	// examples.CreateHost()
	// examples.UpdateHost()
	// examples.DeleteHost()

	//poll
	// examples.PollRequest()
	// examples.PollAck()

	//delete domain
	// examples.DeleteDomainByFile()
}
