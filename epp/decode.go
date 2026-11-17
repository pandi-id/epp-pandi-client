package epp

import (
	"encoding/xml"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// Decode unmarshals a raw EPP response, filling <resData> into a new T and
// returning the response, the typed data, and any EPP-level error
// (frames.Error for 2xxx results). Pass a non-nil ext to also decode the
// <extension> block.
// RFC 5730 Section 2.6: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.6
//
//	resp, data, err := epp.Decode[frames.DomainCheckDataType](raw, nil)
func Decode[T any](raw []byte, ext interface{}) (*frames.Response, *T, error) {
	data := new(T)
	resp := &frames.Response{ResultData: data, Extension: ext}
	if err := xml.Unmarshal(raw, resp); err != nil {
		return nil, nil, fmt.Errorf("decode EPP response: %w", err)
	}
	return resp, data, resp.Err()
}

// DecodeResponse unmarshals a response that carries no <resData> (update,
// delete, logout, poll ack) and returns the EPP-level error, if any.
func DecodeResponse(raw []byte) (*frames.Response, error) {
	resp := &frames.Response{}
	if err := xml.Unmarshal(raw, resp); err != nil {
		return nil, fmt.Errorf("decode EPP response: %w", err)
	}
	return resp, resp.Err()
}
