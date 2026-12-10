package channel

import (
	"context"
	"fmt"
	"log/slog"
	"notification-agent/internal/domain"

	"github.com/twilio/twilio-go"
	openapi "github.com/twilio/twilio-go/rest/api/v2010"
)

type SMSChannel struct {
	client *twilio.RestClient
	from   string
}

func NewSMSChannel(accountSid, authToken, fromPhone string) *SMSChannel {
	client := twilio.NewRestClientWithParams(twilio.ClientParams{
		Username: accountSid,
		Password: authToken,
	})
	return &SMSChannel{
		client: client,
		from:   fromPhone,
	}
}

func (s *SMSChannel) ChannelType() string {
	return "SMS"
}

func (s *SMSChannel) Send(ctx context.Context, n *domain.Notification) error {
	msg, ok := n.Payload["message"].(string)
	if !ok {
		msg = fmt.Sprintf("Alert for %s and otp for this is %s", n.Recipient, n.Payload["otp"])
	}

	params := &openapi.CreateMessageParams{}
	params.SetTo(n.Recipient)
	params.SetFrom(s.from)
	params.SetBody(msg)

	resp, err := s.client.Api.CreateMessage(params)
	if err != nil {
		return fmt.Errorf("failed to send SMS via Twilio: %w", err)
	}

	slog.Info("SMS dispatched", "recipient", n.Recipient, "sid", *resp.Sid)
	return nil
}
