package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// ───────────────────────────────────────────────────────────────────────────────
// Domain transfer sub-operations (RFC 5731 §3.2.4):
//
//   request  — gaining registrar initiates a transfer (requires authInfo)
//   query    — either party checks the status of a pending transfer
//   approve  — losing registrar explicitly approves a pending transfer
//   reject   — losing registrar denies a pending transfer
//   cancel   — gaining registrar withdraws a pending transfer
//
// ICANN Transfer Policy: a pending transfer auto-approves after 5 calendar
// days if the losing registrar takes no action, resulting in trStatus
// "serverApproved". Refer to https://www.icann.org/resources/pages/policy
// for full timing and consent rules.
// ───────────────────────────────────────────────────────────────────────────────

// TransferDomainRequest initiates an inbound transfer for the named domain.
// The gaining registrar must supply the domain's current authInfo password.
func TransferDomainRequest(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.DomainTransferTypeCommand{}
	frame.SetDomain("example.id")
	frame.SetAuthInfo("currentAuthPass") // obtained from the registrant
	frame.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	frame.SetOperation(frames.TransferOpRequest)

	executeTransferDomain(ctx, client, frame, "TransferDomainRequest")
}

// TransferDomainQuery returns the status of a pending inbound or outbound
// transfer without changing it.
func TransferDomainQuery(client *epp.Client) {
	ctx := context.Background()

	frame := &frames.DomainTransferTypeCommand{}
	frame.SetDomain("example.id")
	frame.SetAuthInfo("currentAuthPass")
	frame.SetOperation(frames.TransferOpQuery)

	executeTransferDomain(ctx, client, frame, "TransferDomainQuery")
}

// TransferDomainApprove approves a pending inbound transfer (losing registrar).
// Must be invoked by the registrar currently sponsoring the domain.
func TransferDomainApprove(client *epp.Client) {
	ctx := context.Background()

	frame := &frames.DomainTransferTypeCommand{}
	frame.SetDomain("example.id")
	frame.SetOperation(frames.TransferOpApprove)

	executeTransferDomain(ctx, client, frame, "TransferDomainApprove")
}

// TransferDomainReject denies a pending inbound transfer (losing registrar).
// Reasons for rejection (e.g. authInfo mismatch, registrant dispute) are out
// of band of EPP — the EPP layer only records the refusal.
func TransferDomainReject(client *epp.Client) {
	ctx := context.Background()

	frame := &frames.DomainTransferTypeCommand{}
	frame.SetDomain("example.id")
	frame.SetOperation(frames.TransferOpReject)

	executeTransferDomain(ctx, client, frame, "TransferDomainReject")
}

// TransferDomainCancel withdraws an in-progress transfer the calling
// registrar previously requested (gaining registrar only).
func TransferDomainCancel(client *epp.Client) {
	ctx := context.Background()

	frame := &frames.DomainTransferTypeCommand{}
	frame.SetDomain("example.id")
	frame.SetOperation(frames.TransferOpCancel)

	executeTransferDomain(ctx, client, frame, "TransferDomainCancel")
}

// executeTransferDomain implements the shared 4-step pipeline for every
// transfer sub-operation, so each public function above stays focused on
// the fields specific to its op.
func executeTransferDomain(
	ctx context.Context,
	client *epp.Client,
	frame *frames.DomainTransferTypeCommand,
	label string,
) {
	printSection("Request XML")
	previewRequest(frame)

	raw, err := client.TransferDomain(ctx, frame)
	if err != nil {
		fmt.Printf("%s transport error: %v\n", label, err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	resp, err := parseResponse(raw, &frames.DomainTransferDataType{}, nil)
	if err != nil {
		fmt.Printf("%s error: %v\n", label, err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	d := resp.ResultData.(*frames.DomainTransferDataType).TransferData
	if d.Name == "" {
		return
	}
	fmt.Println("Transfer Data:")
	fmt.Printf("  Domain        : %s\n", d.Name)
	fmt.Printf("  Status        : %s\n", d.TransferStatus)
	fmt.Printf("  Requesting ID : %s @ %s\n", d.RequestingID, d.RequestingDate)
	fmt.Printf("  Acting ID     : %s @ %s\n", d.ActingID, d.ActingDate)
	if d.ExpireDate != "" {
		fmt.Printf("  New Expiry    : %s\n", d.ExpireDate)
	}

	// Help the caller reason about next steps.
	switch d.TransferStatus {
	case frames.DomainTransferPending:
		fmt.Println("↳ Awaiting losing-registrar action. Auto-approves after ~5 days (ICANN policy).")
	case frames.DomainTransferClientApproved, frames.DomainTransferServerApproved:
		fmt.Println("↳ Transfer completed. Domain is now sponsored by the gaining registrar.")
	case frames.DomainTransferClientRejected:
		fmt.Println("↳ Transfer was rejected by the losing registrar.")
	case frames.DomainTransferClientCancelled:
		fmt.Println("↳ Transfer was cancelled by the gaining registrar.")
	case frames.DomainTransferServerCancelled:
		fmt.Println("↳ Transfer was cancelled by the registry.")
	}
}
