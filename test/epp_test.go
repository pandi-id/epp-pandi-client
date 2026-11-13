package test

// epp_test.go — Consolidated EPP test suite
//
// File ini merupakan gabungan dari:
//   - helpers_test.go       (test helpers dan shared utilities)
//   - domain_decode_test.go (domain response decode tests)
//   - contact_decode_test.go (contact response decode tests)
//   - host_decode_test.go   (host response decode tests)
//   - encode_test.go        (XML encode tests)

import (
	"encoding/xml"
	"regexp"
	"strings"
	"testing"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// =============================================================================
// HELPERS
// =============================================================================

type testCase struct {
	name       string
	xmlData    string
	resultData interface{}
	validate   func(*testing.T, *frames.Response)
}

func unmarshalAndValidate(t *testing.T, xmlData string, resultData interface{}) *frames.Response {
	t.Helper()

	response := frames.Response{
		ResultData: resultData,
	}

	err := xml.Unmarshal([]byte(xmlData), &response)
	require.NoError(t, err, "XML unmarshaling should succeed")

	return &response
}

func assertBasicResponse(t *testing.T, response *frames.Response, expectedCode int, expectedMsg string) {
	t.Helper()

	require.NotNil(t, response, "Response should not be nil")
	require.NotEmpty(t, response.Result, "Response should have at least one result")
	require.Equal(t, expectedCode, response.Result[0].Code, "Result code mismatch")
	require.Equal(t, expectedMsg, response.Result[0].Message, "Result message mismatch")
}

func assertTransactionIDs(t *testing.T, response *frames.Response, expectedClientTRID, expectedServerTRID string) {
	t.Helper()

	require.Equal(t, expectedClientTRID, response.TransactionID.ClientTransactionID, "Client transaction ID mismatch")
	require.Equal(t, expectedServerTRID, response.TransactionID.ServerTransactionID, "Server transaction ID mismatch")
}

const (
	eppXMLHeader = `<?xml version="1.0" encoding="UTF-8" standalone="no"?>` + "\n"
	successMsg   = "Command completed successfully"
	successCode  = 1000
)

func wrapEPPResponse(content string) string {
	return eppXMLHeader +
		`<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">` + "\n" +
		`  <response>` + "\n" +
		content + "\n" +
		`  </response>` + "\n" +
		`</epp>`
}

func wrapResultWithTRID(code int, msg, clientTRID, serverTRID string) string {
	return `    <result code="` + string(rune(code+'0')) + `">` + "\n" +
		`      <msg>` + msg + `</msg>` + "\n" +
		`    </result>` + "\n" +
		`    <trID>` + "\n" +
		`      <clTRID>` + clientTRID + `</clTRID>` + "\n" +
		`      <svTRID>` + serverTRID + `</svTRID>` + "\n" +
		`    </trID>`
}

// =============================================================================
// DOMAIN DECODE TESTS
// =============================================================================

// TestDomainCheck tests EPP domain check command responses.
// RFC 5731 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.1
func TestDomainCheck(t *testing.T) {
	tests := []struct {
		name     string
		xmlData  string
		validate func(*testing.T, *frames.DomainCheckDataType)
	}{
		{
			name: "multiple domains with mixed availability",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <resData>
      <domain:chkData xmlns:domain="urn:ietf:params:xml:ns:domain-1.0">
        <domain:cd>
          <domain:name avail="1">example.com</domain:name>
        </domain:cd>
        <domain:cd>
          <domain:name avail="0">example.net</domain:name>
          <domain:reason>In use</domain:reason>
        </domain:cd>
        <domain:cd>
          <domain:name avail="1">example.org</domain:name>
        </domain:cd>
      </domain:chkData>
    </resData>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54321-XYZ</svTRID>
    </trID>`),
			validate: func(t *testing.T, data *frames.DomainCheckDataType) {
				checkData := data.CheckData
				assert.Len(t, checkData.CheckDomain, 3)

				// First domain - available
				assert.Equal(t, "example.com", checkData.CheckDomain[0].Name.Value)
				assert.True(t, checkData.CheckDomain[0].Name.Available)

				// Second domain - not available with reason
				assert.Equal(t, "example.net", checkData.CheckDomain[1].Name.Value)
				assert.False(t, checkData.CheckDomain[1].Name.Available)
				assert.Equal(t, "In use", checkData.CheckDomain[1].Reason)

				// Third domain - available
				assert.Equal(t, "example.org", checkData.CheckDomain[2].Name.Value)
				assert.True(t, checkData.CheckDomain[2].Name.Available)
			},
		},
		{
			name: "single domain available",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <resData>
      <domain:chkData xmlns:domain="urn:ietf:params:xml:ns:domain-1.0">
        <domain:cd>
          <domain:name avail="1">available-domain.com</domain:name>
        </domain:cd>
      </domain:chkData>
    </resData>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54321-XYZ</svTRID>
    </trID>`),
			validate: func(t *testing.T, data *frames.DomainCheckDataType) {
				checkData := data.CheckData
				assert.Len(t, checkData.CheckDomain, 1)
				assert.Equal(t, "available-domain.com", checkData.CheckDomain[0].Name.Value)
				assert.True(t, checkData.CheckDomain[0].Name.Available)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.DomainCheckDataType{})
			assertBasicResponse(t, response, successCode, successMsg)
			assertTransactionIDs(t, response, "ABC-12345", "54321-XYZ")
			tt.validate(t, response.ResultData.(*frames.DomainCheckDataType))
		})
	}
}

// TestDomainCheckErrors tests error responses for domain check operations.
func TestDomainCheckErrors(t *testing.T) {
	tests := []struct {
		name         string
		xmlData      string
		expectedCode int
		expectedMsg  string
	}{
		{
			name: "authorization error",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2201">
							<msg>Authorization error</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2201,
			expectedMsg:  "Authorization error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, nil)
			assert.Equal(t, tt.expectedCode, response.Result[0].Code)
			assert.Equal(t, tt.expectedMsg, response.Result[0].Message)
			assertTransactionIDs(t, response, "ABC-12345", "54321-XYZ")
		})
	}
}

// TestDomainInfo tests EPP domain info command responses.
// RFC 5731 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.2
func TestDomainInfo(t *testing.T) {
	tests := []struct {
		name     string
		xmlData  string
		validate func(*testing.T, *frames.DomainInfoDataType)
	}{
		{
			name: "complete domain info with contacts and hosts",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <resData>
      <domain:infData xmlns:domain="urn:ietf:params:xml:ns:domain-1.0">
        <domain:name>example.com</domain:name>
        <domain:roid>EXAMPLE1-REP</domain:roid>
        <domain:status s="ok"/>
        <domain:registrant>jd1234</domain:registrant>
        <domain:contact type="admin">sh8013</domain:contact>
        <domain:contact type="tech">sh8013</domain:contact>
        <domain:ns>
          <domain:hostObj>ns1.example.com</domain:hostObj>
          <domain:hostObj>ns1.example.net</domain:hostObj>
        </domain:ns>
        <domain:host>ns1.example.com</domain:host>
        <domain:host>ns2.example.com</domain:host>
        <domain:clID>ClientX</domain:clID>
        <domain:crID>ClientY</domain:crID>
        <domain:crDate>1999-04-03T22:00:00.0Z</domain:crDate>
        <domain:upID>ClientX</domain:upID>
        <domain:upDate>1999-12-03T09:00:00.0Z</domain:upDate>
        <domain:exDate>2005-04-03T22:00:00.0Z</domain:exDate>
        <domain:trDate>2000-04-08T09:00:00.0Z</domain:trDate>
        <domain:authInfo>
          <domain:pw>2fooBAR</domain:pw>
        </domain:authInfo>
      </domain:infData>
    </resData>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54322-XYZ</svTRID>
    </trID>`),
			validate: func(t *testing.T, data *frames.DomainInfoDataType) {
				infoData := data.InfoData

				// Basic domain info
				assert.Equal(t, "example.com", infoData.Name)
				assert.Equal(t, "EXAMPLE1-REP", infoData.ROID)
				assert.Equal(t, frames.DomainStatusOk, infoData.Status[0].DomainStatusType)
				assert.Equal(t, "jd1234", infoData.Registrant)

				// Contacts
				assert.Len(t, infoData.Contact, 2)
				assert.Equal(t, "sh8013", infoData.Contact[0].Name)
				assert.Equal(t, frames.ContactTypeAdmin, infoData.Contact[0].Type)
				assert.Equal(t, "sh8013", infoData.Contact[1].Name)
				assert.Equal(t, frames.ContactTypeTech, infoData.Contact[1].Type)

				// Hosts
				assert.Len(t, infoData.Host, 2)
				assert.Equal(t, "ns1.example.com", infoData.Host[0])
				assert.Equal(t, "ns2.example.com", infoData.Host[1])

				// Client and dates
				assert.Equal(t, "ClientX", infoData.ClientID)
				assert.NotZero(t, infoData.CreateDate)
				assert.NotZero(t, infoData.ExpireDate)

				// Auth info
				assert.Equal(t, "2fooBAR", infoData.AuthInfo.Password)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.DomainInfoDataType{})
			assertBasicResponse(t, response, successCode, successMsg)
			assertTransactionIDs(t, response, "ABC-12345", "54322-XYZ")
			tt.validate(t, response.ResultData.(*frames.DomainInfoDataType))
		})
	}
}

// TestDomainInfoErrors tests error responses for domain info operations.
func TestDomainInfoErrors(t *testing.T) {
	tests := []struct {
		name         string
		xmlData      string
		expectedCode int
		expectedMsg  string
	}{
		{
			name: "domain does not exist",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2303">
							<msg>Object does not exist</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2303,
			expectedMsg:  "Object does not exist",
		},
		{
			name: "authorization error",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2201">
							<msg>Authorization error</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2201,
			expectedMsg:  "Authorization error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.DomainInfoDataType{})
			assert.Equal(t, tt.expectedCode, response.Result[0].Code)
			assert.Equal(t, tt.expectedMsg, response.Result[0].Message)
			assertTransactionIDs(t, response, "ABC-12345", "54321-XYZ")
		})
	}
}

// TestDomainCreate tests EPP domain create command responses.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
func TestDomainCreate(t *testing.T) {
	tests := []struct {
		name     string
		xmlData  string
		validate func(*testing.T, *frames.DomainCreateDataType)
	}{
		{
			name: "successful domain creation",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <resData>
      <domain:creData xmlns:domain="urn:ietf:params:xml:ns:domain-1.0">
        <domain:name>example.com</domain:name>
        <domain:crDate>1999-04-03T22:00:00.0Z</domain:crDate>
        <domain:exDate>2001-04-03T22:00:00.0Z</domain:exDate>
      </domain:creData>
    </resData>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54321-XYZ</svTRID>
    </trID>`),
			validate: func(t *testing.T, data *frames.DomainCreateDataType) {
				createData := data.CreateData
				assert.Equal(t, "example.com", createData.Name)
				assert.NotZero(t, createData.CreateDate)
				assert.NotZero(t, createData.ExpireDate)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.DomainCreateDataType{})
			assertBasicResponse(t, response, successCode, successMsg)
			assertTransactionIDs(t, response, "ABC-12345", "54321-XYZ")
			tt.validate(t, response.ResultData.(*frames.DomainCreateDataType))
		})
	}
}

// TestDomainCreateErrors tests error responses for domain create operations.
func TestDomainCreateErrors(t *testing.T) {
	tests := []struct {
		name         string
		xmlData      string
		expectedCode int
		expectedMsg  string
	}{
		{
			name: "domain already exists",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2302">
							<msg>Object exists</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2302,
			expectedMsg:  "Object exists",
		},
		{
			name: "invalid domain name syntax",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2005">
							<msg>Parameter value syntax error</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2005,
			expectedMsg:  "Parameter value syntax error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.DomainCreateDataType{})
			assert.Equal(t, tt.expectedCode, response.Result[0].Code)
			assert.Equal(t, tt.expectedMsg, response.Result[0].Message)
			assertTransactionIDs(t, response, "ABC-12345", "54321-XYZ")
		})
	}
}

// TestDomainTransfer tests EPP domain transfer command responses.
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
func TestDomainTransfer(t *testing.T) {
	tests := []struct {
		name     string
		xmlData  string
		validate func(*testing.T, *frames.DomainTransferDataType)
	}{
		{
			name: "pending transfer",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <resData>
      <domain:trnData xmlns:domain="urn:ietf:params:xml:ns:domain-1.0">
        <domain:name>example.com</domain:name>
        <domain:trStatus>pending</domain:trStatus>
        <domain:reID>ClientX</domain:reID>
        <domain:reDate>2000-06-06T22:00:00.0Z</domain:reDate>
        <domain:acID>ClientY</domain:acID>
        <domain:acDate>2000-06-11T22:00:00.0Z</domain:acDate>
        <domain:exDate>2002-09-08T22:00:00.0Z</domain:exDate>
      </domain:trnData>
    </resData>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54322-XYZ</svTRID>
    </trID>`),
			validate: func(t *testing.T, data *frames.DomainTransferDataType) {
				transferData := data.TransferData
				assert.Equal(t, "example.com", transferData.Name)
				assert.Equal(t, frames.DomainTransferPending, transferData.TransferStatus)
				assert.Equal(t, "ClientX", transferData.RequestingID)
				assert.Equal(t, "ClientY", transferData.ActingID)
				assert.NotZero(t, transferData.RequestingDate)
				assert.NotZero(t, transferData.ActingDate)
				assert.NotZero(t, transferData.ExpireDate)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.DomainTransferDataType{})
			assertBasicResponse(t, response, successCode, successMsg)
			assertTransactionIDs(t, response, "ABC-12345", "54322-XYZ")
			tt.validate(t, response.ResultData.(*frames.DomainTransferDataType))
		})
	}
}

// TestDomainTransferErrors tests error responses for domain transfer operations.
func TestDomainTransferErrors(t *testing.T) {
	tests := []struct {
		name         string
		xmlData      string
		expectedCode int
		expectedMsg  string
	}{
		{
			name: "domain does not exist",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2303">
							<msg>Object does not exist</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2303,
			expectedMsg:  "Object does not exist",
		},
		{
			name: "transfer prohibited",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2304">
							<msg>Object status prohibits operation</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2304,
			expectedMsg:  "Object status prohibits operation",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.DomainTransferDataType{})
			assert.Equal(t, tt.expectedCode, response.Result[0].Code)
			assert.Equal(t, tt.expectedMsg, response.Result[0].Message)
			assertTransactionIDs(t, response, "ABC-12345", "54321-XYZ")
		})
	}
}

// TestDomainRenew tests EPP domain renew command responses.
// RFC 5731 Section 3.2.3: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.3
func TestDomainRenew(t *testing.T) {
	tests := []struct {
		name     string
		xmlData  string
		validate func(*testing.T, *frames.DomainRenewDataType)
	}{
		{
			name: "successful renewal",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <resData>
      <domain:renData xmlns:domain="urn:ietf:params:xml:ns:domain-1.0">
        <domain:name>example.com</domain:name>
        <domain:exDate>2005-04-03T22:00:00.0Z</domain:exDate>
      </domain:renData>
    </resData>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54322-XYZ</svTRID>
    </trID>`),
			validate: func(t *testing.T, data *frames.DomainRenewDataType) {
				renewData := data.RenewData
				assert.Equal(t, "example.com", renewData.Name)
				assert.NotZero(t, renewData.ExpireDate)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.DomainRenewDataType{})
			assertBasicResponse(t, response, successCode, successMsg)
			assertTransactionIDs(t, response, "ABC-12345", "54322-XYZ")
			tt.validate(t, response.ResultData.(*frames.DomainRenewDataType))
		})
	}
}

// TestDomainRenewErrors tests error responses for domain renew operations.
func TestDomainRenewErrors(t *testing.T) {
	tests := []struct {
		name         string
		xmlData      string
		expectedCode int
		expectedMsg  string
	}{
		{
			name: "domain does not exist",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2303">
							<msg>Object does not exist</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2303,
			expectedMsg:  "Object does not exist",
		},
		{
			name: "renewal prohibited",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2304">
							<msg>Object status prohibits operation</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2304,
			expectedMsg:  "Object status prohibits operation",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.DomainRenewDataType{})
			assert.Equal(t, tt.expectedCode, response.Result[0].Code)
			assert.Equal(t, tt.expectedMsg, response.Result[0].Message)
			assertTransactionIDs(t, response, "ABC-12345", "54321-XYZ")
		})
	}
}

// TestDomainUpdate tests EPP domain update command responses.
// RFC 5731 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.5
func TestDomainUpdate(t *testing.T) {
	tests := []struct {
		name    string
		xmlData string
	}{
		{
			name: "successful update",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54321-XYZ</svTRID>
    </trID>`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, nil)
			assertBasicResponse(t, response, successCode, successMsg)
			assertTransactionIDs(t, response, "ABC-12345", "54321-XYZ")
		})
	}
}

// TestDomainUpdateErrors tests error responses for domain update operations.
func TestDomainUpdateErrors(t *testing.T) {
	tests := []struct {
		name         string
		xmlData      string
		expectedCode int
		expectedMsg  string
	}{
		{
			name: "domain does not exist",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2303">
							<msg>Object does not exist</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2303,
			expectedMsg:  "Object does not exist",
		},
		{
			name: "update prohibited",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2304">
							<msg>Object status prohibits operation</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2304,
			expectedMsg:  "Object status prohibits operation",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, nil)
			assert.Equal(t, tt.expectedCode, response.Result[0].Code)
			assert.Equal(t, tt.expectedMsg, response.Result[0].Message)
			assertTransactionIDs(t, response, "ABC-12345", "54321-XYZ")
		})
	}
}

// TestDomainDelete tests EPP domain delete command responses.
// RFC 5731 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.2
func TestDomainDelete(t *testing.T) {
	tests := []struct {
		name    string
		xmlData string
	}{
		{
			name: "successful deletion",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54321-XYZ</svTRID>
    </trID>`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, nil)
			assertBasicResponse(t, response, successCode, successMsg)
			assertTransactionIDs(t, response, "ABC-12345", "54321-XYZ")
		})
	}
}

// TestDomainDeleteErrors tests error responses for domain delete operations.
func TestDomainDeleteErrors(t *testing.T) {
	tests := []struct {
		name         string
		xmlData      string
		expectedCode int
		expectedMsg  string
	}{
		{
			name: "domain does not exist",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2303">
							<msg>Object does not exist</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2303,
			expectedMsg:  "Object does not exist",
		},
		{
			name: "delete prohibited",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2304">
							<msg>Object status prohibits operation</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2304,
			expectedMsg:  "Object status prohibits operation",
		},
		{
			name: "domain has associations",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2305">
							<msg>Object association prohibits operation</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2305,
			expectedMsg:  "Object association prohibits operation",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, nil)
			assert.Equal(t, tt.expectedCode, response.Result[0].Code)
			assert.Equal(t, tt.expectedMsg, response.Result[0].Message)
			assertTransactionIDs(t, response, "ABC-12345", "54321-XYZ")
		})
	}
}

// TestDomainInvalidXML tests handling of invalid XML responses.
func TestDomainInvalidXML(t *testing.T) {
	tests := []struct {
		name        string
		xmlData     string
		expectError bool
	}{
		{
			name:        "malformed XML",
			xmlData:     `<?xml version="1.0"?><epp><response><result code="1000"></response></epp>`,
			expectError: true,
		},
		{
			name:        "empty XML",
			xmlData:     ``,
			expectError: true,
		},
		{
			// Go's xml.Unmarshal does not return an error for wrong namespace;
			// it simply ignores elements that don't match expected namespaces.
			name:        "invalid namespace",
			xmlData:     `<?xml version="1.0"?><epp xmlns="invalid-namespace"><response></response></epp>`,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := &frames.Response{
				ResultData: &frames.DomainInfoDataType{},
			}
			err := xml.Unmarshal([]byte(tt.xmlData), response)
			if tt.expectError {
				assert.Error(t, err, "Expected error for invalid XML")
			} else {
				assert.NoError(t, err, "Expected no error for wrong-namespace XML")
			}
		})
	}
}

// =============================================================================
// CONTACT DECODE TESTS
// =============================================================================

func TestContactCheck(t *testing.T) {
	tests := []struct {
		name     string
		xmlData  string
		validate func(*testing.T, *frames.ContactCheckDataType)
	}{
		{
			name: "multiple contacts with mixed availability",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <resData>
      <contact:chkData xmlns:contact="urn:ietf:params:xml:ns:contact-1.0">
        <contact:cd>
          <contact:id avail="1">sh8013</contact:id>
        </contact:cd>
        <contact:cd>
          <contact:id avail="0">sah8013</contact:id>
          <contact:reason>In use</contact:reason>
        </contact:cd>
        <contact:cd>
          <contact:id avail="1">8013sah</contact:id>
        </contact:cd>
      </contact:chkData>
    </resData>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54322-XYZ</svTRID>
    </trID>`),
			validate: func(t *testing.T, data *frames.ContactCheckDataType) {
				require.Len(t, data.CheckData.Name, 3, "Should have 3 contacts")

				assert.Equal(t, "sh8013", data.CheckData.Name[0].Name.Value)
				assert.True(t, data.CheckData.Name[0].Name.Available)
				assert.Empty(t, data.CheckData.Name[0].Reason)

				assert.Equal(t, "sah8013", data.CheckData.Name[1].Name.Value)
				assert.False(t, data.CheckData.Name[1].Name.Available)
				assert.Equal(t, "In use", data.CheckData.Name[1].Reason)

				assert.Equal(t, "8013sah", data.CheckData.Name[2].Name.Value)
				assert.True(t, data.CheckData.Name[2].Name.Available)
			},
		},
		{
			name: "single available contact",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <resData>
      <contact:chkData xmlns:contact="urn:ietf:params:xml:ns:contact-1.0">
        <contact:cd>
          <contact:id avail="1">newcontact</contact:id>
        </contact:cd>
      </contact:chkData>
    </resData>
    <trID>
      <clTRID>TEST-001</clTRID>
      <svTRID>SVR-001</svTRID>
    </trID>`),
			validate: func(t *testing.T, data *frames.ContactCheckDataType) {
				require.Len(t, data.CheckData.Name, 1)
				assert.Equal(t, "newcontact", data.CheckData.Name[0].Name.Value)
				assert.True(t, data.CheckData.Name[0].Name.Available)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.ContactCheckDataType{})
			assertBasicResponse(t, response, successCode, successMsg)

			checkData := response.ResultData.(*frames.ContactCheckDataType)
			tt.validate(t, checkData)
		})
	}
}

func TestContactInfo(t *testing.T) {
	tests := []struct {
		name     string
		xmlData  string
		validate func(*testing.T, *frames.ContactInfoDataType)
	}{
		{
			name: "complete contact info",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <resData>
      <contact:infData xmlns:contact="urn:ietf:params:xml:ns:contact-1.0">
        <contact:id>sh8013</contact:id>
        <contact:roid>SH8013-REP</contact:roid>
        <contact:status s="linked"/>
        <contact:status s="clientDeleteProhibited"/>
        <contact:postalInfo type="int">
          <contact:name>John Doe</contact:name>
          <contact:org>Example Inc.</contact:org>
          <contact:addr>
            <contact:street>123 Example Dr.</contact:street>
            <contact:street>Suite 100</contact:street>
            <contact:city>Dulles</contact:city>
            <contact:sp>VA</contact:sp>
            <contact:pc>20166-6503</contact:pc>
            <contact:cc>US</contact:cc>
          </contact:addr>
        </contact:postalInfo>
        <contact:voice x="1234">+1.7035555555</contact:voice>
        <contact:fax>+1.7035555556</contact:fax>
        <contact:email>jdoe@example.com</contact:email>
        <contact:clID>ClientY</contact:clID>
        <contact:crID>ClientX</contact:crID>
        <contact:crDate>1999-04-03T22:00:00.0Z</contact:crDate>
        <contact:upID>ClientX</contact:upID>
        <contact:upDate>1999-12-03T09:00:00.0Z</contact:upDate>
        <contact:trDate>2000-04-08T09:00:00.0Z</contact:trDate>
        <contact:authInfo>
          <contact:pw>2fooBAR</contact:pw>
        </contact:authInfo>
        <contact:disclose flag="0">
          <contact:voice/>
          <contact:email/>
        </contact:disclose>
      </contact:infData>
    </resData>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54322-XYZ</svTRID>
    </trID>`),
			validate: func(t *testing.T, data *frames.ContactInfoDataType) {
				infoData := data.InfoData

				assert.Equal(t, "sh8013", infoData.Name)
				assert.Equal(t, "SH8013-REP", infoData.ROID)

				require.Len(t, infoData.Status, 2)
				assert.Equal(t, frames.ContactStatusLinked, infoData.Status[0].ContactStatusType)
				assert.Equal(t, frames.ContactStatusClientDeleteProhibited, infoData.Status[1].ContactStatusType)

				require.NotEmpty(t, infoData.PostalInfo)
				postal := infoData.PostalInfo[0]
				assert.Equal(t, "John Doe", postal.Name)
				assert.Equal(t, "Example Inc.", postal.Organization)
				assert.Equal(t, "Dulles", postal.Address.City)
				assert.Equal(t, "VA", postal.Address.StateProvince)
				assert.Equal(t, "20166-6503", postal.Address.PostalCode)
				assert.Equal(t, "US", postal.Address.CountryCode)

				assert.Equal(t, "+1.7035555555", infoData.Voice.Value)
				assert.Equal(t, "1234", infoData.Voice.X)
				assert.Equal(t, "+1.7035555556", infoData.Fax.Value)
				assert.Equal(t, "jdoe@example.com", infoData.Email)

				assert.Equal(t, "ClientY", infoData.ClientID)
				assert.Equal(t, "ClientX", infoData.CreateID)
				assert.Equal(t, "2fooBAR", infoData.AuthInfo.Password)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.ContactInfoDataType{})
			assertBasicResponse(t, response, successCode, successMsg)

			infoData := response.ResultData.(*frames.ContactInfoDataType)
			tt.validate(t, infoData)
		})
	}
}

func TestContactTransfer(t *testing.T) {
	tests := []struct {
		name     string
		xmlData  string
		validate func(*testing.T, *frames.ContactTransferDataType)
	}{
		{
			name: "pending transfer",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <resData>
      <contact:trnData xmlns:contact="urn:ietf:params:xml:ns:contact-1.0">
        <contact:id>sh8013</contact:id>
        <contact:trStatus>pending</contact:trStatus>
        <contact:reID>ClientX</contact:reID>
        <contact:reDate>2000-06-06T22:00:00.0Z</contact:reDate>
        <contact:acID>ClientY</contact:acID>
        <contact:acDate>2000-06-11T22:00:00.0Z</contact:acDate>
      </contact:trnData>
    </resData>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54322-XYZ</svTRID>
    </trID>`),
			validate: func(t *testing.T, data *frames.ContactTransferDataType) {
				transferData := data.TransferData

				assert.Equal(t, "sh8013", transferData.Name)
				assert.Equal(t, frames.ContactTransferPending, transferData.TransferStatus)
				assert.Equal(t, "ClientX", transferData.RequestingID)
				assert.Equal(t, "ClientY", transferData.ActingID)
				assert.NotZero(t, transferData.RequestingDate)
				assert.NotZero(t, transferData.ActingDate)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.ContactTransferDataType{})
			assertBasicResponse(t, response, successCode, successMsg)

			transferData := response.ResultData.(*frames.ContactTransferDataType)
			tt.validate(t, transferData)
		})
	}
}

func TestContactCreate(t *testing.T) {
	tests := []struct {
		name     string
		xmlData  string
		validate func(*testing.T, *frames.ContactCreateDataType)
	}{
		{
			name: "successful creation",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <resData>
      <contact:creData xmlns:contact="urn:ietf:params:xml:ns:contact-1.0">
        <contact:id>sh8013</contact:id>
        <contact:crDate>1999-04-03T22:00:00.0Z</contact:crDate>
      </contact:creData>
    </resData>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54321-XYZ</svTRID>
    </trID>`),
			validate: func(t *testing.T, data *frames.ContactCreateDataType) {
				assert.Equal(t, "sh8013", data.CreateData.Name)
				assert.NotZero(t, data.CreateData.CreateDate)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.ContactCreateDataType{})
			assertBasicResponse(t, response, successCode, successMsg)

			createData := response.ResultData.(*frames.ContactCreateDataType)
			tt.validate(t, createData)
		})
	}
}

func TestContactDelete(t *testing.T) {
	tests := []struct {
		name    string
		xmlData string
	}{
		{
			name: "successful deletion",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54321-XYZ</svTRID>
    </trID>`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, nil)
			assertBasicResponse(t, response, successCode, successMsg)
		})
	}
}

func TestContactUpdate(t *testing.T) {
	tests := []struct {
		name    string
		xmlData string
	}{
		{
			name: "successful update",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54321-XYZ</svTRID>
    </trID>`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, nil)
			assertBasicResponse(t, response, successCode, successMsg)
		})
	}
}

func TestContactErrors(t *testing.T) {
	tests := []struct {
		name         string
		xmlData      string
		expectedCode int
		expectedMsg  string
	}{
		{
			name: "object does not exist",
			xmlData: wrapEPPResponse(`
    <result code="2303">
      <msg>Object does not exist</msg>
    </result>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54321-XYZ</svTRID>
    </trID>`),
			expectedCode: 2303,
			expectedMsg:  "Object does not exist",
		},
		{
			name: "object already exists",
			xmlData: wrapEPPResponse(`
    <result code="2302">
      <msg>Object already exists</msg>
    </result>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54321-XYZ</svTRID>
    </trID>`),
			expectedCode: 2302,
			expectedMsg:  "Object already exists",
		},
		{
			name: "authorization error",
			xmlData: wrapEPPResponse(`
    <result code="2201">
      <msg>Authorization error</msg>
    </result>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54321-XYZ</svTRID>
    </trID>`),
			expectedCode: 2201,
			expectedMsg:  "Authorization error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, nil)
			assertBasicResponse(t, response, tt.expectedCode, tt.expectedMsg)
		})
	}
}

func TestContactInvalidXML(t *testing.T) {
	tests := []struct {
		name        string
		xmlData     string
		expectError bool
	}{
		{
			name:        "malformed XML",
			xmlData:     `<epp><response><broken`,
			expectError: true,
		},
		{
			name:        "empty XML",
			xmlData:     "",
			expectError: true,
		},
		{
			// Go's xml.Unmarshal does not return an error for wrong namespace;
			// it simply ignores elements that don't match expected namespaces.
			name:        "invalid namespace",
			xmlData:     `<epp xmlns="invalid"><response></response></epp>`,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := frames.Response{}
			err := xml.Unmarshal([]byte(tt.xmlData), &response)
			if tt.expectError {
				require.Error(t, err, "Should fail on invalid XML")
			} else {
				require.NoError(t, err, "Should succeed for wrong-namespace XML")
			}
		})
	}
}

// =============================================================================
// HOST DECODE TESTS
// =============================================================================

// TestHostCheck tests EPP host check command responses.
// RFC 5732 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.1.1
func TestHostCheck(t *testing.T) {
	tests := []struct {
		name     string
		xmlData  string
		validate func(*testing.T, *frames.HostCheckDataType)
	}{
		{
			name: "multiple hosts with mixed availability",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <resData>
      <host:chkData xmlns:host="urn:ietf:params:xml:ns:host-1.0">
        <host:cd>
          <host:name avail="1">ns1.example.com</host:name>
        </host:cd>
        <host:cd>
          <host:name avail="0">ns2.example2.com</host:name>
          <host:reason>In use</host:reason>
        </host:cd>
        <host:cd>
          <host:name avail="1">ns3.example3.com</host:name>
        </host:cd>
      </host:chkData>
    </resData>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54322-XYZ</svTRID>
    </trID>`),
			validate: func(t *testing.T, data *frames.HostCheckDataType) {
				checkData := data.CheckData
				assert.Len(t, checkData.Name, 3)

				assert.Equal(t, "ns1.example.com", checkData.Name[0].Name.Value)
				assert.True(t, checkData.Name[0].Name.Available)

				assert.Equal(t, "ns2.example2.com", checkData.Name[1].Name.Value)
				assert.False(t, checkData.Name[1].Name.Available)
				assert.Equal(t, "In use", checkData.Name[1].Reason)

				assert.Equal(t, "ns3.example3.com", checkData.Name[2].Name.Value)
				assert.True(t, checkData.Name[2].Name.Available)
			},
		},
		{
			name: "single host available",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <resData>
      <host:chkData xmlns:host="urn:ietf:params:xml:ns:host-1.0">
        <host:cd>
          <host:name avail="1">ns1.available.com</host:name>
        </host:cd>
      </host:chkData>
    </resData>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54322-XYZ</svTRID>
    </trID>`),
			validate: func(t *testing.T, data *frames.HostCheckDataType) {
				checkData := data.CheckData
				assert.Len(t, checkData.Name, 1)
				assert.Equal(t, "ns1.available.com", checkData.Name[0].Name.Value)
				assert.True(t, checkData.Name[0].Name.Available)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.HostCheckDataType{})
			assertBasicResponse(t, response, successCode, successMsg)
			assertTransactionIDs(t, response, "ABC-12345", "54322-XYZ")
			tt.validate(t, response.ResultData.(*frames.HostCheckDataType))
		})
	}
}

// TestHostCheckErrors tests error responses for host check operations.
func TestHostCheckErrors(t *testing.T) {
	tests := []struct {
		name         string
		xmlData      string
		expectedCode int
		expectedMsg  string
	}{
		{
			name: "authorization error",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2201">
							<msg>Authorization error</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2201,
			expectedMsg:  "Authorization error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.HostCheckDataType{})
			assert.Equal(t, tt.expectedCode, response.Result[0].Code)
			assert.Equal(t, tt.expectedMsg, response.Result[0].Message)
			assertTransactionIDs(t, response, "ABC-12345", "54321-XYZ")
		})
	}
}

// TestHostInfo tests EPP host info command responses.
// RFC 5732 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.1.2
func TestHostInfo(t *testing.T) {
	tests := []struct {
		name     string
		xmlData  string
		validate func(*testing.T, *frames.HostInfoDataType)
	}{
		{
			name: "complete host info with IPv4 and IPv6 addresses",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <resData>
      <host:infData xmlns:host="urn:ietf:params:xml:ns:host-1.0">
        <host:name>ns1.example.com</host:name>
        <host:roid>NS1_EXAMPLE1-REP</host:roid>
        <host:status s="linked"/>
        <host:status s="clientUpdateProhibited"/>
        <host:addr ip="v4">192.0.2.2</host:addr>
        <host:addr ip="v4">192.0.2.29</host:addr>
        <host:addr ip="v6">1080:0:0:0:8:800:200C:417A</host:addr>
        <host:clID>ClientY</host:clID>
        <host:crID>ClientX</host:crID>
        <host:crDate>1999-04-03T22:00:00.0Z</host:crDate>
        <host:upID>ClientX</host:upID>
        <host:upDate>1999-12-03T09:00:00.0Z</host:upDate>
        <host:trDate>2000-04-08T09:00:00.0Z</host:trDate>
      </host:infData>
    </resData>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54322-XYZ</svTRID>
    </trID>`),
			validate: func(t *testing.T, data *frames.HostInfoDataType) {
				infoData := data.InfoData

				assert.Equal(t, "ns1.example.com", infoData.Name)
				assert.Equal(t, "NS1_EXAMPLE1-REP", infoData.ROID)

				assert.Len(t, infoData.Status, 2)
				assert.Equal(t, frames.HostStatusLinked, infoData.Status[0].HostStatusType)
				assert.Equal(t, frames.HostStatusClientUpdateProhibited, infoData.Status[1].HostStatusType)

				assert.Len(t, infoData.Address, 3)
				assert.Equal(t, "192.0.2.2", infoData.Address[0].Address)
				assert.Equal(t, frames.HostIPv4, infoData.Address[0].IP)
				assert.Equal(t, "192.0.2.29", infoData.Address[1].Address)
				assert.Equal(t, frames.HostIPv4, infoData.Address[1].IP)
				assert.Equal(t, "1080:0:0:0:8:800:200C:417A", infoData.Address[2].Address)
				assert.Equal(t, frames.HostIPv6, infoData.Address[2].IP)

				assert.Equal(t, "ClientY", infoData.ClientID)
				assert.NotZero(t, infoData.CreateDate)
			},
		},
		{
			name: "host info without addresses",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <resData>
      <host:infData xmlns:host="urn:ietf:params:xml:ns:host-1.0">
        <host:name>ns1.example.com</host:name>
        <host:roid>NS1_EXAMPLE1-REP</host:roid>
        <host:status s="ok"/>
        <host:clID>ClientY</host:clID>
        <host:crID>ClientX</host:crID>
        <host:crDate>1999-04-03T22:00:00.0Z</host:crDate>
      </host:infData>
    </resData>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54322-XYZ</svTRID>
    </trID>`),
			validate: func(t *testing.T, data *frames.HostInfoDataType) {
				infoData := data.InfoData
				assert.Equal(t, "ns1.example.com", infoData.Name)
				assert.Equal(t, "NS1_EXAMPLE1-REP", infoData.ROID)
				assert.Len(t, infoData.Address, 0)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.HostInfoDataType{})
			assertBasicResponse(t, response, successCode, successMsg)
			assertTransactionIDs(t, response, "ABC-12345", "54322-XYZ")
			tt.validate(t, response.ResultData.(*frames.HostInfoDataType))
		})
	}
}

// TestHostInfoErrors tests error responses for host info operations.
func TestHostInfoErrors(t *testing.T) {
	tests := []struct {
		name         string
		xmlData      string
		expectedCode int
		expectedMsg  string
	}{
		{
			name: "host does not exist",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2303">
							<msg>Object does not exist</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2303,
			expectedMsg:  "Object does not exist",
		},
		{
			name: "authorization error",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2201">
							<msg>Authorization error</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2201,
			expectedMsg:  "Authorization error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.HostInfoDataType{})
			assert.Equal(t, tt.expectedCode, response.Result[0].Code)
			assert.Equal(t, tt.expectedMsg, response.Result[0].Message)
			assertTransactionIDs(t, response, "ABC-12345", "54321-XYZ")
		})
	}
}

// TestHostCreate tests EPP host create command responses.
// RFC 5732 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.1
func TestHostCreate(t *testing.T) {
	tests := []struct {
		name     string
		xmlData  string
		validate func(*testing.T, *frames.HostCreateDataType)
	}{
		{
			name: "successful host creation",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <resData>
      <host:creData xmlns:host="urn:ietf:params:xml:ns:host-1.0">
        <host:name>ns1.example.com</host:name>
        <host:crDate>1999-04-03T22:00:00.0Z</host:crDate>
      </host:creData>
    </resData>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54322-XYZ</svTRID>
    </trID>`),
			validate: func(t *testing.T, data *frames.HostCreateDataType) {
				createData := data.CreateData
				assert.Equal(t, "ns1.example.com", createData.Name)
				assert.NotZero(t, createData.CreateDate)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.HostCreateDataType{})
			assertBasicResponse(t, response, successCode, successMsg)
			assertTransactionIDs(t, response, "ABC-12345", "54322-XYZ")
			tt.validate(t, response.ResultData.(*frames.HostCreateDataType))
		})
	}
}

// TestHostCreateErrors tests error responses for host create operations.
func TestHostCreateErrors(t *testing.T) {
	tests := []struct {
		name         string
		xmlData      string
		expectedCode int
		expectedMsg  string
	}{
		{
			name: "host already exists",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2302">
							<msg>Object exists</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2302,
			expectedMsg:  "Object exists",
		},
		{
			name: "invalid host name syntax",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2005">
							<msg>Parameter value syntax error</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2005,
			expectedMsg:  "Parameter value syntax error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, &frames.HostCreateDataType{})
			assert.Equal(t, tt.expectedCode, response.Result[0].Code)
			assert.Equal(t, tt.expectedMsg, response.Result[0].Message)
			assertTransactionIDs(t, response, "ABC-12345", "54321-XYZ")
		})
	}
}

// TestHostUpdate tests EPP host update command responses.
// RFC 5732 Section 3.2.3: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.3
func TestHostUpdate(t *testing.T) {
	tests := []struct {
		name    string
		xmlData string
	}{
		{
			name: "successful update",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54321-XYZ</svTRID>
    </trID>`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, nil)
			assertBasicResponse(t, response, successCode, successMsg)
			assertTransactionIDs(t, response, "ABC-12345", "54321-XYZ")
		})
	}
}

// TestHostUpdateErrors tests error responses for host update operations.
func TestHostUpdateErrors(t *testing.T) {
	tests := []struct {
		name         string
		xmlData      string
		expectedCode int
		expectedMsg  string
	}{
		{
			name: "host does not exist",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2303">
							<msg>Object does not exist</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2303,
			expectedMsg:  "Object does not exist",
		},
		{
			name: "update prohibited",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2304">
							<msg>Object status prohibits operation</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2304,
			expectedMsg:  "Object status prohibits operation",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, nil)
			assert.Equal(t, tt.expectedCode, response.Result[0].Code)
			assert.Equal(t, tt.expectedMsg, response.Result[0].Message)
			assertTransactionIDs(t, response, "ABC-12345", "54321-XYZ")
		})
	}
}

// TestHostDelete tests EPP host delete command responses.
// RFC 5732 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.2
func TestHostDelete(t *testing.T) {
	tests := []struct {
		name    string
		xmlData string
	}{
		{
			name: "successful deletion",
			xmlData: wrapEPPResponse(`
    <result code="1000">
      <msg>Command completed successfully</msg>
    </result>
    <trID>
      <clTRID>ABC-12345</clTRID>
      <svTRID>54321-XYZ</svTRID>
    </trID>`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, nil)
			assertBasicResponse(t, response, successCode, successMsg)
			assertTransactionIDs(t, response, "ABC-12345", "54321-XYZ")
		})
	}
}

// TestHostDeleteErrors tests error responses for host delete operations.
func TestHostDeleteErrors(t *testing.T) {
	tests := []struct {
		name         string
		xmlData      string
		expectedCode int
		expectedMsg  string
	}{
		{
			name: "host does not exist",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2303">
							<msg>Object does not exist</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2303,
			expectedMsg:  "Object does not exist",
		},
		{
			name: "delete prohibited",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2304">
							<msg>Object status prohibits operation</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2304,
			expectedMsg:  "Object status prohibits operation",
		},
		{
			name: "host has associations",
			xmlData: `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
				<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
					<response>
						<result code="2305">
							<msg>Object association prohibits operation</msg>
						</result>
						<trID>
							<clTRID>ABC-12345</clTRID>
							<svTRID>54321-XYZ</svTRID>
						</trID>
					</response>
				</epp>`,
			expectedCode: 2305,
			expectedMsg:  "Object association prohibits operation",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := unmarshalAndValidate(t, tt.xmlData, nil)
			assert.Equal(t, tt.expectedCode, response.Result[0].Code)
			assert.Equal(t, tt.expectedMsg, response.Result[0].Message)
			assertTransactionIDs(t, response, "ABC-12345", "54321-XYZ")
		})
	}
}

// TestHostInvalidXML tests handling of invalid XML responses.
func TestHostInvalidXML(t *testing.T) {
	tests := []struct {
		name        string
		xmlData     string
		expectError bool
	}{
		{
			name:        "malformed XML",
			xmlData:     `<?xml version="1.0"?><epp><response><result code="1000"></response></epp>`,
			expectError: true,
		},
		{
			name:        "empty XML",
			xmlData:     ``,
			expectError: true,
		},
		{
			// Go's xml.Unmarshal does not return an error for wrong namespace;
			// it simply ignores elements that don't match expected namespaces.
			name:        "invalid namespace",
			xmlData:     `<?xml version="1.0"?><epp xmlns="invalid-namespace"><response></response></epp>`,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := &frames.Response{
				ResultData: &frames.HostInfoDataType{},
			}
			err := xml.Unmarshal([]byte(tt.xmlData), response)
			if tt.expectError {
				assert.Error(t, err, "Expected error for invalid XML")
			} else {
				assert.NoError(t, err, "Expected no error for wrong-namespace XML")
			}
		})
	}
}

// =============================================================================
// ENCODE TESTS
// =============================================================================

// TestEncodeDomainCreate tests XML encoding for domain create commands.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
func TestEncodeDomainCreate(t *testing.T) {
	tests := []struct {
		name        string
		input       frames.DomainCreateType
		expectedXML string
	}{
		{
			name: "complete domain create with all fields",
			input: frames.DomainCreateType{
				Create: frames.DomainCreate{
					Name: "example.net",
					Period: &frames.Period{
						Value: 12,
						Unit:  "m",
					},
					NameServer: &frames.NameServer{
						HostObject: []string{
							"ns1.example.net",
							"ns2.example.net",
						},
					},
					Registrant: "registrant-00001",
					Contacts: []frames.Contact{
						{
							Name: "contact-00001",
							Type: "tech",
						},
						{
							Name: "contact-00002",
							Type: "admin",
						},
					},
					AuthInfo: &frames.AuthInfo{
						Password: "some-password",
					},
				},
			},
			expectedXML: `<?xml version="1.0" encoding="UTF-8"?>
	<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
	<command>
		<create>
		<domain:create xmlns:domain="urn:ietf:params:xml:ns:domain-1.0" xmlns="urn:ietf:params:xml:ns:domain-1.0">
			<domain:name>example.net</domain:name>
			<domain:period unit="m">12</domain:period>
			<domain:ns>
			<domain:hostObj>ns1.example.net</domain:hostObj>
			<domain:hostObj>ns2.example.net</domain:hostObj>
			</domain:ns>
			<domain:registrant>registrant-00001</domain:registrant>
			<domain:contact type="tech">contact-00001</domain:contact>
			<domain:contact type="admin">contact-00002</domain:contact>
			<domain:authInfo>
			<domain:pw>some-password</domain:pw>
			</domain:authInfo>
		</domain:create>
		</create>
	</command>
	</epp>
`,
		},
		{
			name: "minimal domain create without optional fields",
			input: frames.DomainCreateType{
				Create: frames.DomainCreate{
					Name: "minimal.com",
					Period: &frames.Period{
						Value: 1,
						Unit:  "y",
					},
					Registrant: "registrant-00001",
				},
			},
			expectedXML: `<?xml version="1.0" encoding="UTF-8"?>
	<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
	<command>
		<create>
		<domain:create xmlns:domain="urn:ietf:params:xml:ns:domain-1.0" xmlns="urn:ietf:params:xml:ns:domain-1.0">
			<domain:name>minimal.com</domain:name>
			<domain:period unit="y">1</domain:period>
			<domain:registrant>registrant-00001</domain:registrant>
		</domain:create>
		</create>
	</command>
	</epp>
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := epp.Encode(tt.input, epp.ClientXMLAttributes())
			require.NoError(t, err, "Encoding should succeed")
			assert.Equal(t, collapseXML(tt.expectedXML), collapseXML(string(encoded)), "Generated XML should match expected (whitespace-insensitive)")
		})
	}
}

// collapseXML strips inter-element whitespace so encode assertions do not
// depend on indentation.
func collapseXML(s string) string {
	return interElementWS.ReplaceAllString(strings.TrimSpace(s), "><")
}

var interElementWS = regexp.MustCompile(`>\s+<`)

// TestEncodeContactCreate tests XML encoding for contact create commands.
// RFC 5733 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.1
func TestEncodeContactCreate(t *testing.T) {
	tests := []struct {
		name        string
		input       frames.ContactCreateType
		validateXML func(*testing.T, string)
	}{
		{
			name: "contact create with postal info",
			input: frames.ContactCreateType{
				Create: frames.ContactCreate{
					ID: "contact-12345",
					PostalInfo: []frames.PostalInfo{
						{
							Name:         "John Doe",
							Organization: "Example Corp",
							Address: frames.Address{
								Street:        []string{"123 Example St", "Suite 100"},
								City:          "Anytown",
								StateProvince: "CA",
								PostalCode:    "12345",
								CountryCode:   "US",
							},
							Type: frames.PostalInfoInternational,
						},
					},
					Voice: &frames.E164Type{
						Value: "+1.5555551234",
						X:     "123",
					},
					Email: "contact@example.com",
					AuthInfo: &frames.AuthInfo{
						Password: "contact-password",
					},
				},
			},
			validateXML: func(t *testing.T, xml string) {
				assert.Contains(t, xml, "<contact:id>contact-12345</contact:id>")
				assert.Contains(t, xml, "<contact:name>John Doe</contact:name>")
				assert.Contains(t, xml, "<contact:email>contact@example.com</contact:email>")
				assert.Contains(t, xml, "<contact:voice x=\"123\">+1.5555551234</contact:voice>")
				assert.Contains(t, xml, "<contact:pw>contact-password</contact:pw>")
				assert.Contains(t, xml, `xmlns:contact="urn:ietf:params:xml:ns:contact-1.0"`)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := epp.Encode(tt.input, epp.ClientXMLAttributes())
			require.NoError(t, err, "Encoding should succeed")
			tt.validateXML(t, string(encoded))
		})
	}
}

// TestEncodeHostCreate tests XML encoding for host create commands.
// RFC 5732 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.1
func TestEncodeHostCreate(t *testing.T) {
	tests := []struct {
		name        string
		input       frames.HostCreateType
		validateXML func(*testing.T, string)
	}{
		{
			name: "host create with IPv4 and IPv6 addresses",
			input: frames.HostCreateType{
				Create: frames.HostCreate{
					Name: "ns1.example.com",
					Address: []frames.HostAddress{
						{
							Address: "192.0.2.1",
							IP:      frames.HostIPv4,
						},
						{
							Address: "2001:0db8::1",
							IP:      frames.HostIPv6,
						},
					},
				},
			},
			validateXML: func(t *testing.T, xml string) {
				assert.Contains(t, xml, "<host:name>ns1.example.com</host:name>")
				assert.Contains(t, xml, `<host:addr ip="v4">192.0.2.1</host:addr>`)
				assert.Contains(t, xml, `<host:addr ip="v6">2001:0db8::1</host:addr>`)
				assert.Contains(t, xml, `xmlns:host="urn:ietf:params:xml:ns:host-1.0"`)
			},
		},
		{
			name: "host create without addresses",
			input: frames.HostCreateType{
				Create: frames.HostCreate{
					Name: "ns2.example.com",
				},
			},
			validateXML: func(t *testing.T, xml string) {
				assert.Contains(t, xml, "<host:name>ns2.example.com</host:name>")
				assert.NotContains(t, xml, "<host:addr")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := epp.Encode(tt.input, epp.ClientXMLAttributes())
			require.NoError(t, err, "Encoding should succeed")
			tt.validateXML(t, string(encoded))
		})
	}
}

// TestEncodeCheck tests XML encoding for check commands.
func TestEncodeCheck(t *testing.T) {
	tests := []struct {
		name        string
		input       interface{}
		validateXML func(*testing.T, string)
	}{
		{
			name: "domain check multiple domains",
			input: frames.DomainCheckType{
				Check: frames.DomainCheck{
					Names: []string{
						"example1.com",
						"example2.com",
						"example3.com",
					},
				},
			},
			validateXML: func(t *testing.T, xml string) {
				assert.Contains(t, xml, "<domain:name>example1.com</domain:name>")
				assert.Contains(t, xml, "<domain:name>example2.com</domain:name>")
				assert.Contains(t, xml, "<domain:name>example3.com</domain:name>")
			},
		},
		{
			name: "contact check multiple contacts",
			input: frames.ContactCheckType{
				Check: frames.ContactCheck{
					Names: []string{
						"contact-001",
						"contact-002",
					},
				},
			},
			validateXML: func(t *testing.T, xml string) {
				assert.Contains(t, xml, "<contact:id>contact-001</contact:id>")
				assert.Contains(t, xml, "<contact:id>contact-002</contact:id>")
			},
		},
		{
			name: "host check multiple hosts",
			input: frames.HostCheckType{
				Check: frames.HostCheck{
					Names: []string{
						"ns1.example.com",
						"ns2.example.com",
					},
				},
			},
			validateXML: func(t *testing.T, xml string) {
				assert.Contains(t, xml, "<host:name>ns1.example.com</host:name>")
				assert.Contains(t, xml, "<host:name>ns2.example.com</host:name>")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := epp.Encode(tt.input, epp.ClientXMLAttributes())
			require.NoError(t, err, "Encoding should succeed")
			tt.validateXML(t, string(encoded))
		})
	}
}

// TestEncodeInfo tests XML encoding for info commands.
func TestEncodeInfo(t *testing.T) {
	tests := []struct {
		name        string
		input       interface{}
		validateXML func(*testing.T, string)
	}{
		{
			name: "domain info",
			input: frames.DomainInfoType{
				Info: frames.DomainInfo{
					Name: frames.DomainInfoName{
						Name:  "example.com",
						Hosts: frames.DomainHostsAll,
					},
				},
			},
			validateXML: func(t *testing.T, xml string) {
				assert.Contains(t, xml, `<domain:name hosts="all">example.com</domain:name>`)
			},
		},
		{
			name: "contact info",
			input: frames.ContactInfoType{
				Info: frames.ContactInfo{
					Name: "contact-12345",
				},
			},
			validateXML: func(t *testing.T, xml string) {
				assert.Contains(t, xml, "<contact:id>contact-12345</contact:id>")
			},
		},
		{
			name: "host info",
			input: frames.HostInfoType{
				Info: frames.HostInfo{
					Name: "ns1.example.com",
				},
			},
			validateXML: func(t *testing.T, xml string) {
				assert.Contains(t, xml, "<host:name>ns1.example.com</host:name>")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := epp.Encode(tt.input, epp.ClientXMLAttributes())
			require.NoError(t, err, "Encoding should succeed")
			tt.validateXML(t, string(encoded))
		})
	}
}

// TestEncodeDelete tests XML encoding for delete commands.
func TestEncodeDelete(t *testing.T) {
	tests := []struct {
		name        string
		input       interface{}
		validateXML func(*testing.T, string)
	}{
		{
			name: "domain delete",
			input: frames.DomainDeleteType{
				Delete: frames.DomainDelete{
					Name: "example.com",
				},
			},
			validateXML: func(t *testing.T, xml string) {
				assert.Contains(t, xml, "<domain:name>example.com</domain:name>")
				assert.Contains(t, xml, "<delete>")
			},
		},
		{
			name: "contact delete",
			input: frames.ContactDeleteType{
				Delete: frames.ContactDelete{
					Name: "contact-12345",
				},
			},
			validateXML: func(t *testing.T, xml string) {
				assert.Contains(t, xml, "<contact:id>contact-12345</contact:id>")
			},
		},
		{
			name: "host delete",
			input: frames.HostDeleteType{
				Delete: frames.HostDelete{
					Name: "ns1.example.com",
				},
			},
			validateXML: func(t *testing.T, xml string) {
				assert.Contains(t, xml, "<host:name>ns1.example.com</host:name>")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := epp.Encode(tt.input, epp.ClientXMLAttributes())
			require.NoError(t, err, "Encoding should succeed")
			tt.validateXML(t, string(encoded))
		})
	}
}

// TestEncodeInvalidInput tests error handling for invalid inputs.
func TestEncodeInvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input interface{}
	}{
		{
			name:  "nil input",
			input: nil,
		},
		{
			name:  "empty struct",
			input: struct{}{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := epp.Encode(tt.input, epp.ClientXMLAttributes())
			// Encoding may or may not fail depending on implementation
			// This test documents the behavior
			t.Logf("Encoding result for %s: error=%v", tt.name, err)
		})
	}
}

// TestEncodeXMLStructure tests that generated XML has correct structure.
func TestEncodeXMLStructure(t *testing.T) {
	input := frames.DomainCheckType{
		Check: frames.DomainCheck{
			Names: []string{"example.com"},
		},
	}

	encoded, err := epp.Encode(input, epp.ClientXMLAttributes())
	require.NoError(t, err)

	xmlStr := string(encoded)

	assert.True(t, strings.HasPrefix(xmlStr, "<?xml version="), "Should have XML declaration")
	assert.Contains(t, xmlStr, `xmlns="urn:ietf:params:xml:ns:epp-1.0"`, "Should have EPP namespace")
	assert.Contains(t, xmlStr, "<epp", "Should have epp root element")
	assert.Contains(t, xmlStr, "<command>", "Should have command element")
	assert.Contains(t, xmlStr, "</epp>", "Should close epp element")
}
