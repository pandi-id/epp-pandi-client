# XML Frames Reference

Dokumentasi lengkap struktur XML frame yang digunakan oleh package `frames/` untuk marshal dan unmarshal perintah EPP.

---

## Namespace Constants

Didefinisikan di `frames/types.go`:

```go
const (
    NameSpaceContact = "urn:ietf:params:xml:ns:contact-1.0"
    NameSpaceDomain  = "urn:ietf:params:xml:ns:domain-1.0"
    NameSpaceEPP10   = "urn:ietf:params:xml:ns:epp-1.0"
    NameSpaceHost    = "urn:ietf:params:xml:ns:host-1.0"
)
```

---

## Response Frame

Didefinisikan di `frames/response.go`.

### `Response`

```go
type Response struct {
    Result        []Result      `xml:"response>result"`
    MessageQ      *MessageQueue `xml:"response>msgQ,omitempty"`
    ResultData    interface{}   `xml:"response>resData,omitempty"`
    Extension     interface{}   `xml:"response>extension,omitempty"`
    TransactionID TransactionID `xml:"response>trID"`
}
```

Field `ResultData` diisi dengan pointer ke tipe response yang spesifik sebelum di-unmarshal:

```go
response := frames.Response{
    ResultData: &frames.DomainInfoDataType{},
}
xml.Unmarshal(data, &response)
```

### `Result`

```go
type Result struct {
    Code          int                 `xml:"code,attr"`
    Message       string              `xml:"msg"`
    Value         interface{}         `xml:"value"`
    ExternalValue *ExternalErrorValue `xml:"extValue,omitempty"`
}
```

### `TransactionID`

```go
type TransactionID struct {
    ClientTransactionID string `xml:"clTRID,omitempty"`
    ServerTransactionID string `xml:"svTRID"`
}
```

### `MessageQueue`

```go
type MessageQueue struct {
    QueueDate *time.Time `xml:"qDate,omitempty"`
    Message   string     `xml:"msg,omitempty"`
    Count     int        `xml:"count,attr"`
    ID        string     `xml:"id,attr"`
}
```

### XML Contoh Response

```xml
<?xml version="1.0" encoding="UTF-8" standalone="no"?>
<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
  <response>
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <resData>
      <!-- data spesifik command di sini -->
    </resData>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54321-XYZ</svTRID>
    </trID>
  </response>
</epp>
```

---

## Domain Frames

RFC 5731: https://www.rfc-editor.org/rfc/rfc5731.html

### Check Domain

**Request** (`frames/domain.go`) — RFC 5731 Section 3.1.1

```go
type DomainCheckType struct {
    Check DomainCheck `xml:"urn:ietf:params:xml:ns:domain-1.0 command>check>check"`
}

type DomainCheck struct {
    Names []string `xml:"name"`
}
```

```go
// Cara pakai
frame := frames.DomainCheckType{
    Check: frames.DomainCheck{
        Names: []string{"example.com", "example.net"},
    },
}
```

XML yang dihasilkan:
```xml
<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
  <command>
    <check>
      <domain:check xmlns:domain="urn:ietf:params:xml:ns:domain-1.0">
        <domain:name>example.com</domain:name>
        <domain:name>example.net</domain:name>
      </domain:check>
    </check>
  </command>
</epp>
```

**Response** (`frames/response_domain.go`)

```go
type DomainCheckDataType struct {
    CheckData DomainCheckData `xml:"urn:ietf:params:xml:ns:domain-1.0 chkData"`
}

type DomainCheckData struct {
    CheckDomain []CheckType `xml:"cd"`
}

// CheckType dari frames/types.go
type CheckType struct {
    Name   CheckName `xml:"name"`
    Reason string    `xml:"reason,omitempty"`
}

type CheckName struct {
    Value     string `xml:",chardata"`
    Available bool   `xml:"avail,attr"`
}
```

```go
// Cara unmarshal response
response := frames.Response{
    ResultData: &frames.DomainCheckDataType{},
}
xml.Unmarshal(data, &response)

data := response.ResultData.(*frames.DomainCheckDataType)
for _, cd := range data.CheckData.CheckDomain {
    fmt.Printf("%s: available=%v\n", cd.Name.Value, cd.Name.Available)
}
```

---

### Info Domain

**Request** (`frames/domain.go`) — RFC 5731 Section 3.1.2

```go
type DomainInfoType struct {
    Info DomainInfo `xml:"urn:ietf:params:xml:ns:domain-1.0 command>info>info"`
}

type DomainInfo struct {
    Name     DomainInfoName `xml:"name"`
    AuthInfo *AuthInfo      `xml:"authInfo,omitempty"`
}

type DomainInfoName struct {
    Name  string          `xml:",chardata"`
    Hosts DomainHostsType `xml:"hosts,attr,omitempty"`
}

// Konstanta DomainHostsType
const (
    DomainHostsAll  DomainHostsType = "all"
    DomainHostsDel  DomainHostsType = "del"
    DomainHostsNone DomainHostsType = "none"
    DomainHostsSub  DomainHostsType = "sub"
)
```

```go
// Cara pakai
frame := frames.DomainInfoType{
    Info: frames.DomainInfo{
        Name: frames.DomainInfoName{
            Name:  "example.com",
            Hosts: frames.DomainHostsAll,
        },
    },
}
```

**Response** (`frames/response_domain.go`)

```go
type DomainInfoDataType struct {
    InfoData DomainInfoData `xml:"urn:ietf:params:xml:ns:domain-1.0 infData"`
}

type DomainInfoData struct {
    Name         string         `xml:"name"`
    ROID         string         `xml:"roid"`
    Status       []DomainStatus `xml:"status,omitempty"`
    Registrant   string         `xml:"registrant,omitempty"`
    Contact      []Contact      `xml:"contact,omitempty"`
    NameServer   *NameServer    `xml:"ns,omitempty"`
    Host         []string       `xml:"host,omitempty"`
    ClientID     string         `xml:"clID"`
    CreateID     string         `xml:"crID,omitempty"`
    CreateDate   *time.Time     `xml:"crDate,omitempty"`
    UpdateID     string         `xml:"upID,omitempty"`
    UpdateDate   *time.Time     `xml:"upDate,omitempty"`
    ExpireDate   *time.Time     `xml:"exDate,omitempty"`
    TransferDate *time.Time     `xml:"trDate,omitempty"`
    AuthInfo     *AuthInfo      `xml:"authInfo,omitempty"`
}
```

---

### Create Domain

**Request** (`frames/create_domain.go`) — RFC 5731 Section 3.2.1

```go
type DomainCreateType struct {
    Create DomainCreate `xml:"urn:ietf:params:xml:ns:domain-1.0 command>create>create"`
}

type DomainCreate struct {
    Name       string      `xml:"name"`
    Period     Period      `xml:"period,omitempty"`
    NameServer NameServer  `xml:"ns,omitempty"`
    Registrant string      `xml:"registrant,omitempty"`
    Contacts   []Contact   `xml:"contact,omitempty"`
    AuthInfo   *AuthInfo   `xml:"authInfo,omitempty"`
}

type Period struct {
    Value int    `xml:",chardata"`
    Unit  string `xml:"unit,attr"`
}

type NameServer struct {
    HostObject []string     `xml:"hostObj,omitempty"`
    HostAttr   []HostAttr   `xml:"hostAttr,omitempty"`
}

type Contact struct {
    Name string `xml:",chardata"`
    Type string `xml:"type,attr"`
}

type AuthInfo struct {
    Password string `xml:"pw"`
}
```

```go
// Cara pakai
frame := frames.DomainCreateType{
    Create: frames.DomainCreate{
        Name: "example.id",
        Period: &frames.Period{Value: 1, Unit: "y"},
        NameServer: &frames.NameServer{
            HostObject: []string{"ns1.example.id", "ns2.example.id"},
        },
        Registrant: "reg-001",
        Contacts: []frames.Contact{
            {Name: "admin-001", Type: "admin"},
            {Name: "tech-001",  Type: "tech"},
        },
        AuthInfo: &frames.AuthInfo{Password: "p4ssw0rd"},
    },
}
```

**Response** (`frames/response_domain.go`)

```go
type DomainCreateDataType struct {
    CreateData DomainCreateData `xml:"urn:ietf:params:xml:ns:domain-1.0 creData"`
}

type DomainCreateData struct {
    Name       string    `xml:"name"`
    CreateDate time.Time `xml:"crDate"`
    ExpireDate time.Time `xml:"exDate"`
}
```

---

### Renew Domain

**Request** (`frames/domain.go`) — RFC 5731 Section 3.2.3

```go
type DomainRenewType struct {
    Renew DomainRenew `xml:"urn:ietf:params:xml:ns:domain-1.0 command>renew>renew"`
}

type DomainRenew struct {
    Name       string    `xml:"name"`
    ExpireDate time.Time `xml:"curExpDate"`
    Period     Period    `xml:"period,omitempty"`
}
```

**Response** (`frames/response_domain.go`)

```go
type DomainRenewDataType struct {
    RenewData DomainRenewData `xml:"urn:ietf:params:xml:ns:domain-1.0 renData"`
}

type DomainRenewData struct {
    Name       string    `xml:"name"`
    ExpireDate time.Time `xml:"exDate"`
}
```

---

### Delete Domain

**Request** (`frames/domain.go`) — RFC 5731 Section 3.2.2

```go
type DomainDeleteType struct {
    Delete DomainDelete `xml:"urn:ietf:params:xml:ns:domain-1.0 command>delete>delete"`
}

type DomainDelete struct {
    Name string `xml:"name"`
}
```

Delete response tidak memiliki `resData` — hanya result code `1000`.

---

### Transfer Domain

**Request** (`frames/domain.go`) — RFC 5731 Section 3.2.4

```go
type DomainTransferTypeCommand struct {
    Command DomainTransferType `xml:"command>transfer"`
}

type DomainTransferType struct {
    Transfer  DomainTransfer `xml:"urn:ietf:params:xml:ns:domain-1.0 transfer"`
    Operation string         `xml:"op,attr"`
}

type DomainTransfer struct {
    Name     string    `xml:"name"`
    Period   Period    `xml:"period,omitempty"`
    AuthInfo *AuthInfo `xml:"authInfo,omitempty"`
}
```

Operation values: `"request"`, `"approve"`, `"reject"`, `"cancel"`, `"query"`

**Response** (`frames/response_domain.go`)

```go
type DomainTransferDataType struct {
    TransferData DomainTransferData `xml:"urn:ietf:params:xml:ns:domain-1.0 trnData"`
}

type DomainTransferData struct {
    Name           string                   `xml:"name"`
    TransferStatus DomainTransferStatusType `xml:"trStatus"`
    RequestingID   string                   `xml:"reID"`
    RequestingDate string                   `xml:"reDate"`
    ActingID       string                   `xml:"acID"`
    ActingDate     string                   `xml:"acDate"`
    ExpireDate     string                   `xml:"exDate,omitempty"`
}

// Transfer status constants
const (
    DomainTransferClientApproved  DomainTransferStatusType = "clientApproved"
    DomainTransferClientCancelled DomainTransferStatusType = "clientCancelled"
    DomainTransferClientRejected  DomainTransferStatusType = "clientRejected"
    DomainTransferPending         DomainTransferStatusType = "pending"
    DomainTransferServerApproved  DomainTransferStatusType = "serverApproved"
    DomainTransferServerCancelled DomainTransferStatusType = "serverCancelled"
)
```

---

### Update Domain

**Request** (`frames/update_domain.go`) — RFC 5731 Section 3.2.5

Update domain tidak memiliki `resData` — hanya result code `1000`.

---

### Restore Domain (RGP)

**Request** (`frames/restore_domain.go`)

Restore menggunakan EPP extension RGP. Tidak ada `resData` spesifik — result code menentukan keberhasilan.

---

## Contact Frames

RFC 5733: https://www.rfc-editor.org/rfc/rfc5733.html

### Check Contact

**Request** (`frames/contact.go`) — RFC 5733 Section 3.1.1

```go
type ContactCheckType struct {
    Check ContactCheck `xml:"urn:ietf:params:xml:ns:contact-1.0 command>check>check"`
}

type ContactCheck struct {
    Names []string `xml:"id"`
}
```

**Response** (`frames/response_contact.go`)

```go
type ContactCheckDataType struct {
    CheckData ContactCheckData `xml:"urn:ietf:params:xml:ns:contact-1.0 chkData"`
}

type ContactCheckData struct {
    Name []ContactCheckType `xml:"cd"`
}
```

---

### Info Contact

**Request** (`frames/contact.go`) — RFC 5733 Section 3.1.2

```go
type ContactInfoType struct {
    Info ContactInfo `xml:"urn:ietf:params:xml:ns:contact-1.0 command>info>info"`
}

type ContactInfo struct {
    Name     string    `xml:"id"`
    AuthInfo *AuthInfo `xml:"authInfo,omitempty"`
}
```

**Response** (`frames/response_contact.go`)

```go
type ContactInfoDataType struct {
    InfoData ContactInfoData `xml:"urn:ietf:params:xml:ns:contact-1.0 infData"`
}

type ContactInfoData struct {
    Name       string        `xml:"id"`
    ROID       string        `xml:"roid"`
    Status     []ContactStatus `xml:"status,omitempty"`
    PostalInfo []PostalInfo  `xml:"postalInfo,omitempty"`
    Voice      E164Type      `xml:"voice,omitempty"`
    Fax        E164Type      `xml:"fax,omitempty"`
    Email      string        `xml:"email"`
    ClientID   string        `xml:"clID"`
    CreateID   string        `xml:"crID,omitempty"`
    CreateDate string        `xml:"crDate,omitempty"`
    UpdateID   string        `xml:"upID,omitempty"`
    UpdateDate string        `xml:"upDate,omitempty"`
    TransferDate string      `xml:"trDate,omitempty"`
    AuthInfo   *AuthInfo     `xml:"authInfo,omitempty"`
    Disclose   *Disclose     `xml:"disclose,omitempty"`
}
```

---

### Create Contact

**Request** (`frames/create_contact.go`) — RFC 5733 Section 3.2.1

```go
type ContactCreateType struct {
    Create ContactCreate `xml:"urn:ietf:params:xml:ns:contact-1.0 command>create>create"`
}

type ContactCreate struct {
    ID         string       `xml:"id"`
    PostalInfo []PostalInfo `xml:"postalInfo"`
    Voice      E164Type     `xml:"voice,omitempty"`
    Fax        E164Type     `xml:"fax,omitempty"`
    Email      string       `xml:"email"`
    AuthInfo   AuthInfo     `xml:"authInfo"`
    Disclose   *Disclose    `xml:"disclose,omitempty"`
}

type PostalInfo struct {
    Name         string  `xml:"name"`
    Organization string  `xml:"org,omitempty"`
    Address      Address `xml:"addr"`
    Type         PostalInfoType `xml:"type,attr"`
}

type Address struct {
    Street        []string `xml:"street"`
    City          string   `xml:"city"`
    StateProvince string   `xml:"sp,omitempty"`
    PostalCode    string   `xml:"pc,omitempty"`
    CountryCode   string   `xml:"cc"`
}

type E164Type struct {
    Value string `xml:",chardata"`
    X     string `xml:"x,attr,omitempty"`
}

// PostalInfo type constants
const (
    PostalInfoInternational PostalInfoType = "int"
    PostalInfoLocal         PostalInfoType = "loc"
)
```

**Response** (`frames/response_contact.go`)

```go
type ContactCreateDataType struct {
    CreateData ContactCreateData `xml:"urn:ietf:params:xml:ns:contact-1.0 creData"`
}

type ContactCreateData struct {
    Name       string `xml:"id"`
    CreateDate string `xml:"crDate"`
}
```

---

### Transfer Contact

**Response** (`frames/response_contact.go`) — RFC 5733 Section 3.2.4

```go
type ContactTransferDataType struct {
    TransferData ContactTransferData `xml:"urn:ietf:params:xml:ns:contact-1.0 trnData"`
}

type ContactTransferData struct {
    Name           string                    `xml:"id"`
    TransferStatus ContactTransferStatusType `xml:"trStatus"`
    RequestingID   string                    `xml:"reID"`
    RequestingDate string                    `xml:"reDate"`
    ActingID       string                    `xml:"acID"`
    ActingDate     string                    `xml:"acDate"`
}

// Status constants
const (
    ContactTransferPending         ContactTransferStatusType = "pending"
    ContactTransferClientApproved  ContactTransferStatusType = "clientApproved"
    ContactTransferClientRejected  ContactTransferStatusType = "clientRejected"
    ContactTransferClientCancelled ContactTransferStatusType = "clientCancelled"
    ContactTransferServerApproved  ContactTransferStatusType = "serverApproved"
    ContactTransferServerCancelled ContactTransferStatusType = "serverCancelled"
)
```

---

### Contact Status Constants

```go
const (
    ContactStatusLinked                  ContactStatusType = "linked"
    ContactStatusOk                      ContactStatusType = "ok"
    ContactStatusClientDeleteProhibited  ContactStatusType = "clientDeleteProhibited"
    ContactStatusClientTransferProhibited ContactStatusType = "clientTransferProhibited"
    ContactStatusClientUpdateProhibited  ContactStatusType = "clientUpdateProhibited"
    ContactStatusPendingCreate           ContactStatusType = "pendingCreate"
    ContactStatusPendingDelete           ContactStatusType = "pendingDelete"
    ContactStatusPendingTransfer         ContactStatusType = "pendingTransfer"
    ContactStatusPendingUpdate           ContactStatusType = "pendingUpdate"
    ContactStatusServerDeleteProhibited  ContactStatusType = "serverDeleteProhibited"
    ContactStatusServerTransferProhibited ContactStatusType = "serverTransferProhibited"
    ContactStatusServerUpdateProhibited  ContactStatusType = "serverUpdateProhibited"
)
```

---

## Host Frames

RFC 5732: https://www.rfc-editor.org/rfc/rfc5732.html

### Check Host

**Request** (`frames/host.go`) — RFC 5732 Section 3.1.1

```go
type HostCheckType struct {
    Check HostCheck `xml:"urn:ietf:params:xml:ns:host-1.0 command>check>check"`
}

type HostCheck struct {
    Names []string `xml:"name"`
}
```

**Response** (`frames/response_host.go`)

```go
type HostCheckDataType struct {
    CheckData HostCheckData `xml:"urn:ietf:params:xml:ns:host-1.0 chkData"`
}

type HostCheckData struct {
    Name []HostCheckType `xml:"cd"`
}
```

---

### Info Host

**Request** (`frames/host.go`) — RFC 5732 Section 3.1.2

```go
type HostInfoType struct {
    Info HostInfo `xml:"urn:ietf:params:xml:ns:host-1.0 command>info>info"`
}

type HostInfo struct {
    Name string `xml:"name"`
}
```

**Response** (`frames/response_host.go`)

```go
type HostInfoDataType struct {
    InfoData HostInfoData `xml:"urn:ietf:params:xml:ns:host-1.0 infData"`
}

type HostInfoData struct {
    Name       string        `xml:"name"`
    ROID       string        `xml:"roid"`
    Status     []HostStatus  `xml:"status,omitempty"`
    Address    []HostAddress `xml:"addr,omitempty"`
    ClientID   string        `xml:"clID"`
    CreateID   string        `xml:"crID,omitempty"`
    CreateDate *time.Time    `xml:"crDate,omitempty"`
    UpdateID   string        `xml:"upID,omitempty"`
    UpdateDate *time.Time    `xml:"upDate,omitempty"`
    TransferDate *time.Time  `xml:"trDate,omitempty"`
}

type HostAddress struct {
    Address string      `xml:",chardata"`
    IP      HostIPType  `xml:"ip,attr"`
}

// IP type constants
const (
    HostIPv4 HostIPType = "v4"
    HostIPv6 HostIPType = "v6"
)
```

---

### Create Host

**Request** (`frames/create_host.go`) — RFC 5732 Section 3.2.1

```go
type HostCreateType struct {
    Create HostCreate `xml:"urn:ietf:params:xml:ns:host-1.0 command>create>create"`
}

type HostCreate struct {
    Name    string        `xml:"name"`
    Address []HostAddress `xml:"addr,omitempty"`
}
```

```go
// Cara pakai
frame := frames.HostCreateType{
    Create: frames.HostCreate{
        Name: "ns1.example.id",
        Address: []frames.HostAddress{
            {Address: "192.0.2.1", IP: frames.HostIPv4},
            {Address: "2001:db8::1", IP: frames.HostIPv6},
        },
    },
}
```

**Response** (`frames/response_host.go`)

```go
type HostCreateDataType struct {
    CreateData HostCreateData `xml:"urn:ietf:params:xml:ns:host-1.0 creData"`
}

type HostCreateData struct {
    Name       string     `xml:"name"`
    CreateDate *time.Time `xml:"crDate"`
}
```

---

### Host Status Constants

```go
const (
    HostStatusLinked                  HostStatusType = "linked"
    HostStatusOk                      HostStatusType = "ok"
    HostStatusClientDeleteProhibited  HostStatusType = "clientDeleteProhibited"
    HostStatusClientUpdateProhibited  HostStatusType = "clientUpdateProhibited"
    HostStatusPendingCreate           HostStatusType = "pendingCreate"
    HostStatusPendingDelete           HostStatusType = "pendingDelete"
    HostStatusPendingUpdate           HostStatusType = "pendingUpdate"
    HostStatusServerDeleteProhibited  HostStatusType = "serverDeleteProhibited"
    HostStatusServerUpdateProhibited  HostStatusType = "serverUpdateProhibited"
    HostStatusClientUpdateProhibited  HostStatusType = "clientUpdateProhibited"
    HostStatusServerUpdateProhibited  HostStatusType = "serverUpdateProhibited"
)
```

---

## Shared Types

### `AuthInfo`

```go
type AuthInfo struct {
    Password string `xml:"pw"`
}
```

### `Period`

```go
type Period struct {
    Value int    `xml:",chardata"`
    Unit  string `xml:"unit,attr"` // "y" (year) atau "m" (month)
}
```

### `NameServer`

```go
type NameServer struct {
    HostObject []string   `xml:"hostObj,omitempty"`
    HostAttr   []HostAttr `xml:"hostAttr,omitempty"`
}

type HostAttr struct {
    Name    string        `xml:"hostName"`
    Address []HostAddress `xml:"hostAddr,omitempty"`
}
```

---

## Pola Umum Penggunaan

### Encode (Marshal) — Kirim ke Server

```go
import "github.com/al0fayz/epp-pandi-client/epp"
import "github.com/al0fayz/epp-pandi-client/frames"

// 1. Buat frame
frame := frames.DomainCheckType{
    Check: frames.DomainCheck{
        Names: []string{"example.id"},
    },
}

// 2. Encode ke XML
xmlBytes, err := epp.Encode(frame, epp.ClientXMLAttributes())
if err != nil {
    // handle error
}

// 3. Kirim via client
response, err := client.CheckDomain(ctx, &frame)
```

### Decode (Unmarshal) — Terima dari Server

```go
import "encoding/xml"

// 1. Siapkan container response dengan ResultData yang sesuai
response := frames.Response{
    ResultData: &frames.DomainInfoDataType{},
}

// 2. Unmarshal XML
err := xml.Unmarshal(xmlBytes, &response)
if err != nil {
    // handle error
}

// 3. Cek result code
if response.Result[0].Code != 1000 {
    // handle error code
}

// 4. Akses data
infoData := response.ResultData.(*frames.DomainInfoDataType)
fmt.Println(infoData.InfoData.Name)
```

---

## Tabel Referensi Frame

| Operasi               | Request Frame              | Response Frame               | RFC               |
|-----------------------|---------------------------|------------------------------|-------------------|
| Check Domain          | `DomainCheckType`          | `DomainCheckDataType`         | RFC 5731 §3.1.1   |
| Info Domain           | `DomainInfoType`           | `DomainInfoDataType`         | RFC 5731 §3.1.2   |
| Create Domain         | `DomainCreateType`         | `DomainCreateDataType`       | RFC 5731 §3.2.1   |
| Delete Domain         | `DomainDeleteType`         | *(no resData)*               | RFC 5731 §3.2.2   |
| Renew Domain          | `DomainRenewType`          | `DomainRenewDataType`        | RFC 5731 §3.2.3   |
| Transfer Domain       | `DomainTransferTypeCommand`| `DomainTransferDataType`     | RFC 5731 §3.2.4   |
| Update Domain         | *(update_domain.go)*       | *(no resData)*               | RFC 5731 §3.2.5   |
| Check Contact         | `ContactCheckType`         | `ContactCheckDataType`       | RFC 5733 §3.1.1   |
| Info Contact          | `ContactInfoType`          | `ContactInfoDataType`        | RFC 5733 §3.1.2   |
| Create Contact        | `ContactCreateType`        | `ContactCreateDataType`      | RFC 5733 §3.2.1   |
| Delete Contact        | `ContactDeleteType`        | *(no resData)*               | RFC 5733 §3.2.2   |
| Transfer Contact      | *(contact.go)*             | `ContactTransferDataType`    | RFC 5733 §3.2.4   |
| Update Contact        | *(update_contact.go)*      | *(no resData)*               | RFC 5733 §3.2.5   |
| Check Host            | `HostCheckType`            | `HostCheckDataType`          | RFC 5732 §3.1.1   |
| Info Host             | `HostInfoType`             | `HostInfoDataType`           | RFC 5732 §3.1.2   |
| Create Host           | `HostCreateType`           | `HostCreateDataType`         | RFC 5732 §3.2.1   |
| Delete Host           | `HostDeleteType`           | *(no resData)*               | RFC 5732 §3.2.2   |
| Update Host           | *(update_host.go)*         | *(no resData)*               | RFC 5732 §3.2.3   |
