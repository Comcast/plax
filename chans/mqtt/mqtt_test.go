package mqtt

import (
	"testing"
	"time"

	"github.com/Comcast/plax/dsl"
	mq "github.com/eclipse/paho.mqtt.golang"
)

func TestDocs(t *testing.T) {
	(&MQTT{}).DocSpec().Write("mqtt")
}

type recordingClient struct {
	mq.Client
	published, subscribed byte
}

type completedToken struct{ mq.Token }

func (completedToken) WaitTimeout(time.Duration) bool { return true }
func (completedToken) Error() error                   { return nil }

func (c *recordingClient) Publish(_ string, qos byte, _ bool, _ interface{}) mq.Token {
	c.published = qos
	return completedToken{}
}

func (c *recordingClient) Subscribe(_ string, qos byte, _ mq.MessageHandler) mq.Token {
	c.subscribed = qos
	return completedToken{}
}

func TestMQTTQoS(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts map[string]interface{}
		want byte
	}{
		{"default", nil, 1},
		{"at most once", map[string]interface{}{"QoS": 0}, 0},
		{"at least once", map[string]interface{}{"QoS": 1}, 1},
		{"exactly once", map[string]interface{}{"QoS": 2}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := dsl.NewCtx(nil)
			ch, err := NewMQTTChan(ctx, tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			client := &recordingClient{published: 255, subscribed: 255}
			ch.(*MQTT).client = client

			if err := ch.Sub(ctx, "topic"); err != nil {
				t.Fatal(err)
			}
			if err := ch.Pub(ctx, dsl.Msg{Topic: "topic", Payload: "hello"}); err != nil {
				t.Fatal(err)
			}
			if client.published != tc.want || client.subscribed != tc.want {
				t.Fatalf("publish QoS %d, subscribe QoS %d, want both %d", client.published, client.subscribed, tc.want)
			}
		})
	}
}

func TestInvalidMQTTQoS(t *testing.T) {
	for _, qos := range []int{-1, 3, 256} {
		if _, err := NewMQTTChan(dsl.NewCtx(nil), map[string]interface{}{"QoS": qos}); err == nil {
			t.Errorf("accepted QoS %d", qos)
		}
	}
}
