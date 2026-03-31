package epp

import (
	"bytes"
	"encoding/xml"
	"os"
	"path/filepath"
	"testing"
)

func loadGoldenFile(t *testing.T, filename string) []byte {
	t.Helper()
	//path get root folder of project and then join with test/testdata/golden/filename
	rootPath, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get current working directory: %v", err)
	}
	// Navigate up from epp package to project root
	rootPath = filepath.Dir(rootPath)
	path := filepath.Join(rootPath, "test", "testdata", "golden", filename)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to load golden file %s: %v", filename, err)
	}
	return data
}

func TestGoldenFiles(t *testing.T) {
	tests := []struct {
		name     string
		filename string
	}{
		{"greeting", "greeting.xml"},
		{"login_success", "login_success.xml"},
		{"domain_check", "domain_check.xml"},
		{"domain_info", "domain_info.xml"},
		{"domain_create", "domain_create.xml"},
		{"error_auth", "error_auth.xml"},
		{"poll_message", "poll_message.xml"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := loadGoldenFile(t, tt.filename)

			if len(data) == 0 {
				t.Error("golden file is empty")
			}

			decoder := xml.NewDecoder(bytes.NewReader(data))
			for {
				if _, err := decoder.Token(); err != nil {
					if err.Error() == "EOF" {
						break
					}
					t.Errorf("golden file is not valid XML: %v", err)
					break
				}
			}
		})
	}
}

func TestGreetingGolden(t *testing.T) {
	data := loadGoldenFile(t, "greeting.xml")

	type Greeting struct {
		XMLName  xml.Name `xml:"epp"`
		Greeting struct {
			SvID   string `xml:"svID"`
			SvDate string `xml:"svDate"`
		} `xml:"greeting"`
	}

	var greeting Greeting
	if err := xml.Unmarshal(data, &greeting); err != nil {
		t.Fatalf("failed to unmarshal greeting: %v", err)
	}

	if greeting.Greeting.SvID != "PANDI EPP Server" {
		t.Errorf("expected svID='PANDI EPP Server', got '%s'", greeting.Greeting.SvID)
	}
}

func TestDomainCheckGolden(t *testing.T) {
	data := loadGoldenFile(t, "domain_check.xml")

	type Response struct {
		XMLName  xml.Name `xml:"epp"`
		Response struct {
			Result struct {
				Code int    `xml:"code,attr"`
				Msg  string `xml:"msg"`
			} `xml:"result"`
		} `xml:"response"`
	}

	var resp Response
	if err := xml.Unmarshal(data, &resp); err != nil {
		t.Fatalf("failed to unmarshal domain check: %v", err)
	}

	if resp.Response.Result.Code != 1000 {
		t.Errorf("expected code=1000, got %d", resp.Response.Result.Code)
	}

	if resp.Response.Result.Msg != "Command completed successfully" {
		t.Errorf("expected success message, got '%s'", resp.Response.Result.Msg)
	}
}

func TestErrorResponseGolden(t *testing.T) {
	data := loadGoldenFile(t, "error_auth.xml")

	type Response struct {
		XMLName  xml.Name `xml:"epp"`
		Response struct {
			Result struct {
				Code int    `xml:"code,attr"`
				Msg  string `xml:"msg"`
			} `xml:"result"`
		} `xml:"response"`
	}

	var resp Response
	if err := xml.Unmarshal(data, &resp); err != nil {
		t.Fatalf("failed to unmarshal error response: %v", err)
	}

	if resp.Response.Result.Code != 2002 {
		t.Errorf("expected error code=2002, got %d", resp.Response.Result.Code)
	}

	if resp.Response.Result.Msg != "Invalid authorization information" {
		t.Errorf("expected auth error message, got '%s'", resp.Response.Result.Msg)
	}
}
