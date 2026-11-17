package epp

import (
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

type DomainCreateBuilder struct {
	domain      string
	period      int
	periodUnit  frames.PeriodUnit
	nameservers []string
	registrant  string
	contacts    []frames.Contact
	authInfo    string
}

func NewDomainCreateBuilder(domain string) *DomainCreateBuilder {
	return &DomainCreateBuilder{
		domain:     domain,
		period:     1,
		periodUnit: frames.PeriodUnitYear,
	}
}

func (b *DomainCreateBuilder) WithPeriod(period int, unit frames.PeriodUnit) *DomainCreateBuilder {
	b.period = period
	b.periodUnit = unit
	return b
}

func (b *DomainCreateBuilder) WithNameservers(ns ...string) *DomainCreateBuilder {
	b.nameservers = append(b.nameservers, ns...)
	return b
}

func (b *DomainCreateBuilder) WithRegistrant(registrant string) *DomainCreateBuilder {
	b.registrant = registrant
	return b
}

func (b *DomainCreateBuilder) WithContact(contactType frames.ContactType, contactID string) *DomainCreateBuilder {
	b.contacts = append(b.contacts, frames.Contact{
		Type: contactType,
		Name: contactID,
	})
	return b
}

func (b *DomainCreateBuilder) WithAuthInfo(authInfo string) *DomainCreateBuilder {
	b.authInfo = authInfo
	return b
}

func (b *DomainCreateBuilder) Build() *frames.DomainCreateType {
	create := &frames.DomainCreateType{
		Create: frames.DomainCreate{
			Name: b.domain,
			Period: &frames.Period{
				Unit:  b.periodUnit,
				Value: b.period,
			},
			Registrant: b.registrant,
			Contacts:   b.contacts,
		},
	}

	if len(b.nameservers) > 0 {
		create.Create.NameServer = &frames.NameServer{
			HostObject: b.nameservers,
		}
	}

	if b.authInfo != "" {
		create.Create.AuthInfo = &frames.AuthInfo{
			Password: b.authInfo,
		}
	}

	return create
}
