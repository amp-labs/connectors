package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/providers/zoom"
	"github.com/amp-labs/connectors/test/utils"
	connTest "github.com/amp-labs/connectors/test/zoom"
)

var objectName = "meetings"

type CreateMeetingPayload struct {
	Topic     string          `json:"topic"`
	Type      int             `json:"type"`
	StartTime string          `json:"start_time"`
	Duration  int             `json:"duration"`
	Timezone  string          `json:"timezone"`
	Agenda    string          `json:"agenda"`
	Settings  MeetingSettings `json:"settings"`
}

type MeetingSettings struct {
	HostVideo        bool   `json:"host_video"`
	ParticipantVideo bool   `json:"participant_video"`
	JoinBeforeHost   bool   `json:"join_before_host"`
	MuteUponEntry    bool   `json:"mute_upon_entry"`
	ApprovalType     int    `json:"approval_type"`
	Audio            string `json:"audio"`
	AutoRecording    string `json:"auto_recording"`
}

func main() {
	// Handle Ctrl-C gracefully.
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	// Set up slog logging.
	utils.SetupLogging()

	conn := connTest.GetZoomConnector(ctx)

	slog.Info("> TEST Create Meeting")
	slog.Info("Creating a meeting...")

	createMeeting(ctx, conn, &CreateMeetingPayload{
		Topic:     "Connector test meeting",
		Type:      2, // Scheduled meeting.
		StartTime: "2027-01-15T10:00:00Z",
		Duration:  30,
		Timezone:  "UTC",
		Agenda:    "Test agenda",
		Settings: MeetingSettings{
			HostVideo:        false,
			ParticipantVideo: false,
			JoinBeforeHost:   false,
			MuteUponEntry:    true,
			ApprovalType:     2, // No registration required.
			Audio:            "both",
			AutoRecording:    "none",
		},
	})

	slog.Info("> Successful test completion")
}

func createMeeting(ctx context.Context, conn *zoom.Connector, payload *CreateMeetingPayload) {
	res, err := conn.Write(ctx, common.WriteParams{
		ObjectName: objectName,
		RecordId:   "",
		RecordData: payload,
	})
	if err != nil {
		utils.Fail("error writing to zoom", "error", err)
	}

	if !res.Success {
		utils.Fail("failed to create a meeting")
	}

	utils.DumpJSON(res, os.Stdout)
}
