package examples

import (
	"context"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// LaunchInfoDomain queries the status of a sunrise application by its
// application ID (returned in <launch:creData> at create time).
// RFC 8334 Section 3.2: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.2
func LaunchInfoDomain(client *epp.Client) error {
	cmd := &frames.DomainInfoType{}
	cmd.SetDomain("my-trademark.id")
	cmd.SetExtension(frames.LaunchInfoExtensionType{
		Info: frames.LaunchInfo{
			Phase:         frames.LaunchPhase{Name: "sunrise"},
			ApplicationID: "2393-9323-E08C-03B1",
		},
	})

	raw, err := client.InfoDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("launch info: %w", err)
	}

	launch := &frames.LaunchInfoDataType{}
	resp, data, err := epp.Decode[frames.DomainInfoDataType](raw, launch)
	if err != nil {
		return err
	}
	fmt.Printf("Result: %d %s\n", resp.Code(), resp.Message())
	fmt.Printf("Domain: %s\n", data.InfoData.Name)
	fmt.Printf("Phase:  %s application %s status %s\n",
		launch.InfoData.Phase.Name, launch.InfoData.ApplicationID, launch.InfoData.Status.Status)
	return nil
}
