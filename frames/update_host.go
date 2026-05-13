package frames

// HostUpdateType represents a host update command.
// RFC 5732 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.5
type HostUpdateType struct {
	Update HostUpdate `xml:"urn:ietf:params:xml:ns:host-1.0 command>update>update"`
}

// HostUpdate represents a host update request to the EPP server.
type HostUpdate struct {
	Name   string         `xml:"name"`
	Add    *HostAddRemove `xml:"add,omitempty"`
	Remove *HostAddRemove `xml:"rem,omitempty"`
	Change string         `xml:"chg>name,omitempty"`
}

// HostAddRemove represents data that can be added or removed while updating a host.
// RFC 5732 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.5
type HostAddRemove struct {
	Address []HostAddress `xml:"addr,omitempty"`
	Status  []HostStatus  `xml:"status,omitempty"`
}

// HostStatus represents statuses for a host.
type HostStatus struct {
	Status         string         `xml:",chardata"`
	HostStatusType HostStatusType `xml:"s,attr"`
	Language       string         `xml:"lang,attr,omitempty"`
}

// HostStatusType represents available status values.
// RFC 5732 Section 2.3: https://www.rfc-editor.org/rfc/rfc5732.html#section-2.3
type HostStatusType string

const (
	HostStatusClientDeleteProhibited HostStatusType = "clientDeleteProhibited"
	HostStatusClientUpdateProhibited HostStatusType = "clientUpdateProhibited"
	HostStatusLinked                 HostStatusType = "linked"
	HostStatusOk                     HostStatusType = "ok"
	HostStatusPendingCreate          HostStatusType = "pendingCreate"
	HostStatusPendingDelete          HostStatusType = "pendingDelete"
	HostStatusPendingTransfer        HostStatusType = "pendingTransfer"
	HostStatusPendingUpdate          HostStatusType = "pendingUpdate"
	HostStatusServerDeleteProhibited HostStatusType = "serverDeleteProhibited"
	HostStatusServerUpdateProhibited HostStatusType = "serverUpdateProhibited"
)

func (h *HostUpdateType) SetHost(host string) {
	h.Update.Name = host
}

func (h *HostUpdateType) AddAddr(addr HostAddress) {
	if h.Update.Add == nil {
		h.Update.Add = &HostAddRemove{}
	}
	h.Update.Add.Address = append(h.Update.Add.Address, addr)
}

func (h *HostUpdateType) RemoveAddr(addr HostAddress) {
	if h.Update.Remove == nil {
		h.Update.Remove = &HostAddRemove{}
	}
	h.Update.Remove.Address = append(h.Update.Remove.Address, addr)
}

func (h *HostUpdateType) ChangeHost(host string) {
	h.Update.Change = host
}

func (h *HostUpdateType) AddStatus(status HostStatus) {
	if h.Update.Add == nil {
		h.Update.Add = &HostAddRemove{}
	}
	h.Update.Add.Status = append(h.Update.Add.Status, status)
}

func (h *HostUpdateType) RemoveStatus(status HostStatus) {
	if h.Update.Remove == nil {
		h.Update.Remove = &HostAddRemove{}
	}
	h.Update.Remove.Status = append(h.Update.Remove.Status, status)
}
