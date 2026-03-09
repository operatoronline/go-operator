package discord

import (
	"github.com/operatoronline/go-operator/pkg/bus"
	"github.com/operatoronline/go-operator/pkg/channels"
	"github.com/operatoronline/go-operator/pkg/config"
)

func init() {
	channels.RegisterFactory("discord", func(cfg *config.Config, b *bus.MessageBus) (channels.Channel, error) {
		return NewDiscordChannel(cfg.Channels.Discord, b)
	})
}
