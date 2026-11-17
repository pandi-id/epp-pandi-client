// eppctl runs exactly one EPP command per invocation inside a full session:
//
//	connect → login → <command> → logout → close
//
// Usage:
//
//	go run ./examples/cmd/eppctl <command> [args]
//
// Commands:
//
//	hello                                  <hello>, print the server greeting
//	login                                  login then logout only
//	check-domain  <name> [name...]         RFC 5731 §3.1.1
//	info-domain   <name>                   RFC 5731 §3.1.2
//	check-contact <id> [id...]             RFC 5733 §3.1.1
//	info-contact  <id>                     RFC 5733 §3.1.2
//	check-host    <name> [name...]         RFC 5732 §3.1.1
//	info-host     <name>                   RFC 5732 §3.1.2
//	poll                                   RFC 5730 §2.9.2.3 (op=req)
//	poll-ack      <msgID>                  RFC 5730 §2.9.2.3 (op=ack)
//	multi-session [-sessions N] [-workers N] <name> [name...]
//	                                       concurrent checks over a SessionPool
//
// Configuration comes from .env (see .env.example). Set EPP_DEBUG=true to see
// the greeting and every request/response as XML on stderr.
package main

import (
	"context"
	"encoding/xml"
	"flag"
	"fmt"
	"os"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/examples"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

type command struct {
	minArgs int
	usage   string
	run     func(ctx context.Context, c *epp.Client, args []string) error
}

var commands = map[string]command{
	"hello":         {0, "", hello},
	"login":         {0, "", func(context.Context, *epp.Client, []string) error { fmt.Println("login OK"); return nil }},
	"check-domain":  {1, "<name> [name...]", checkDomain},
	"info-domain":   {1, "<name>", infoDomain},
	"check-contact": {1, "<id> [id...]", checkContact},
	"info-contact":  {1, "<id>", infoContact},
	"check-host":    {1, "<name> [name...]", checkHost},
	"info-host":     {1, "<name>", infoHost},
	"poll":          {0, "", pollReq},
	"poll-ack":      {1, "<msgID>", pollAck},
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	name, args := os.Args[1], os.Args[2:]

	if name == "multi-session" {
		if err := multiSession(args); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}

	cmd, ok := commands[name]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", name)
		usage()
		os.Exit(2)
	}
	if len(args) < cmd.minArgs {
		fmt.Fprintf(os.Stderr, "usage: eppctl %s %s\n", name, cmd.usage)
		os.Exit(2)
	}

	// One session per invocation: login → command → logout.
	err := examples.WithSession(func(ctx context.Context, c *epp.Client) error {
		return cmd.run(ctx, c, args)
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: eppctl <command> [args]")
	fmt.Fprintln(os.Stderr, "commands: hello, login, check-domain, info-domain, check-contact, info-contact,")
	fmt.Fprintln(os.Stderr, "          check-host, info-host, poll, poll-ack, multi-session")
	fmt.Fprintln(os.Stderr, "set EPP_DEBUG=true to print request/response XML")
}

// decode unmarshals a raw EPP response into frames.Response with the given
// resData target, prints the result line, and returns an error for non-1xxx codes.
// RFC 5730 Section 3: https://www.rfc-editor.org/rfc/rfc5730.html#section-3
func decode(raw []byte, resData interface{}) (*frames.Response, error) {
	resp := &frames.Response{ResultData: resData}
	if err := xml.Unmarshal(raw, resp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if len(resp.Result) == 0 {
		return nil, fmt.Errorf("response has no <result>")
	}
	r := resp.Result[0]
	fmt.Printf("Result: %d %s\n", r.Code, r.Message)
	if r.Code >= 2000 {
		msg := r.Message
		if r.ExternalValue != nil && r.ExternalValue.Reason != "" {
			msg += ": " + r.ExternalValue.Reason
		}
		return resp, fmt.Errorf("EPP error %d: %s", r.Code, msg)
	}
	return resp, nil
}

// ---- session ----

// hello sends <hello> and prints the greeting.
// RFC 5730 Section 2.3: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.3
func hello(ctx context.Context, c *epp.Client, _ []string) error {
	raw, err := c.Hello(ctx)
	if err != nil {
		return err
	}
	fmt.Println(string(raw))
	return nil
}

// ---- domain ----

func checkDomain(ctx context.Context, c *epp.Client, names []string) error {
	cmd := &frames.DomainCheckType{}
	cmd.SetMultiDomain(names)

	raw, err := c.CheckDomain(ctx, cmd)
	if err != nil {
		return err
	}
	resp, err := decode(raw, &frames.DomainCheckDataType{})
	if err != nil {
		return err
	}
	for _, cd := range resp.ResultData.(*frames.DomainCheckDataType).CheckData.CheckDomain {
		printAvail(cd.Name.Value, cd.Name.Available, cd.Reason)
	}
	return nil
}

func infoDomain(ctx context.Context, c *epp.Client, args []string) error {
	cmd := &frames.DomainInfoType{}
	cmd.SetDomain(args[0])

	raw, err := c.InfoDomain(ctx, cmd)
	if err != nil {
		return err
	}
	resp, err := decode(raw, &frames.DomainInfoDataType{})
	if err != nil {
		return err
	}
	d := resp.ResultData.(*frames.DomainInfoDataType).InfoData
	fmt.Printf("Name:       %s\nROID:       %s\nRegistrant: %s\nSponsor:    %s\n", d.Name, d.ROID, d.Registrant, d.ClientID)
	if d.CreateDate != nil {
		fmt.Printf("Created:    %s\n", d.CreateDate.Format("2006-01-02"))
	}
	if d.ExpireDate != nil {
		fmt.Printf("Expires:    %s\n", d.ExpireDate.Format("2006-01-02"))
	}
	for _, s := range d.Status {
		fmt.Printf("Status:     %s\n", s.DomainStatusType)
	}
	for _, ct := range d.Contact {
		fmt.Printf("Contact:    %-8s %s\n", ct.Type, ct.Name)
	}
	if d.NameServer != nil {
		for _, ns := range d.NameServer.HostObject {
			fmt.Printf("NS:         %s\n", ns)
		}
	}
	return nil
}

// ---- contact ----

func checkContact(ctx context.Context, c *epp.Client, ids []string) error {
	cmd := &frames.ContactCheckType{}
	cmd.SetMultiContact(ids)

	raw, err := c.CheckContact(ctx, cmd)
	if err != nil {
		return err
	}
	resp, err := decode(raw, &frames.ContactCheckDataType{})
	if err != nil {
		return err
	}
	for _, cd := range resp.ResultData.(*frames.ContactCheckDataType).CheckData.Name {
		printAvail(cd.Name.Value, cd.Name.Available, cd.Reason)
	}
	return nil
}

func infoContact(ctx context.Context, c *epp.Client, args []string) error {
	cmd := &frames.ContactInfoType{}
	cmd.SetContact(args[0])

	raw, err := c.InfoContact(ctx, cmd)
	if err != nil {
		return err
	}
	resp, err := decode(raw, &frames.ContactInfoDataType{})
	if err != nil {
		return err
	}
	d := resp.ResultData.(*frames.ContactInfoDataType).InfoData
	voice := ""
	if d.Voice != nil {
		voice = d.Voice.Value
	}
	fmt.Printf("ID:         %s\nROID:       %s\nEmail:      %s\nVoice:      %s\nSponsor:    %s\n", d.Name, d.ROID, d.Email, voice, d.ClientID)
	for _, p := range d.PostalInfo {
		fmt.Printf("Postal[%s]: %s, %s, %s %s, %s\n", p.Type, p.Name, p.Address.City, p.Address.StateProvince, p.Address.PostalCode, p.Address.CountryCode)
	}
	for _, s := range d.Status {
		fmt.Printf("Status:     %s\n", s.ContactStatusType)
	}
	return nil
}

// ---- host ----

func checkHost(ctx context.Context, c *epp.Client, names []string) error {
	cmd := &frames.HostCheckType{}
	cmd.SetMultiHost(names)

	raw, err := c.CheckHost(ctx, cmd)
	if err != nil {
		return err
	}
	resp, err := decode(raw, &frames.HostCheckDataType{})
	if err != nil {
		return err
	}
	for _, cd := range resp.ResultData.(*frames.HostCheckDataType).CheckData.Name {
		printAvail(cd.Name.Value, cd.Name.Available, cd.Reason)
	}
	return nil
}

func infoHost(ctx context.Context, c *epp.Client, args []string) error {
	cmd := &frames.HostInfoType{}
	cmd.SetHost(args[0])

	raw, err := c.InfoHost(ctx, cmd)
	if err != nil {
		return err
	}
	resp, err := decode(raw, &frames.HostInfoDataType{})
	if err != nil {
		return err
	}
	d := resp.ResultData.(*frames.HostInfoDataType).InfoData
	fmt.Printf("Name:       %s\nROID:       %s\nSponsor:    %s\n", d.Name, d.ROID, d.ClientID)
	for _, a := range d.Address {
		fmt.Printf("Addr[%s]:   %s\n", a.IP, a.Address)
	}
	for _, s := range d.Status {
		fmt.Printf("Status:     %s\n", s.HostStatusType)
	}
	return nil
}

// ---- poll ----

func pollReq(ctx context.Context, c *epp.Client, _ []string) error {
	cmd := &frames.Poll{Poll: frames.PollCommand{Operation: frames.PollOperationRequest}}

	raw, err := c.Poll(ctx, cmd)
	if err != nil {
		return err
	}
	resp, err := decode(raw, nil)
	if err != nil {
		return err
	}
	if resp.MessageQ == nil {
		fmt.Println("Queue empty")
		return nil
	}
	q := resp.MessageQ
	fmt.Printf("Queue:      count=%d id=%s\nMessage:    %s\n", q.Count, q.ID, q.Message)
	fmt.Printf("Ack with:   eppctl poll-ack %s\n", q.ID)
	return nil
}

func pollAck(ctx context.Context, c *epp.Client, args []string) error {
	id := args[0]
	cmd := &frames.Poll{Poll: frames.PollCommand{Operation: frames.PollOperationAcknowledge, MessageID: &id}}

	raw, err := c.Poll(ctx, cmd)
	if err != nil {
		return err
	}
	resp, err := decode(raw, nil)
	if err != nil {
		return err
	}
	if resp.MessageQ != nil {
		fmt.Printf("Remaining:  %d\n", resp.MessageQ.Count)
	}
	return nil
}

// ---- multi-session ----

func multiSession(args []string) error {
	fs := flag.NewFlagSet("multi-session", flag.ContinueOnError)
	sessions := fs.Int("sessions", 2, "number of pooled EPP sessions")
	workers := fs.Int("workers", 4, "number of concurrent workers")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return fmt.Errorf("usage: eppctl multi-session [-sessions N] [-workers N] <name> [name...]")
	}
	_, err := examples.MultiSession(fs.Args(), *sessions, *workers)
	return err
}

func printAvail(name string, avail bool, reason string) {
	state := "unavailable"
	if avail {
		state = "available"
	}
	if reason != "" {
		reason = " (" + reason + ")"
	}
	fmt.Printf("  %-30s %s%s\n", name, state, reason)
}
