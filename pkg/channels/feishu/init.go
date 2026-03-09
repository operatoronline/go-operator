package feishu

import (
	"github.com/operatoronline/go-operator/pkg/bus"
	"github.com/operatoronline/go-operator/pkg/channels"
	"github.com/operatoronline/go-operator/pkg/config"
)

func init() {
	channels.RegisterFactory("feishu", func(cfg *config.Config, b *bus.MessageBus) (channels.Channel, error) {
		return NewFeishuChannel(cfg.Channels.Feishu, b)
	})
}
