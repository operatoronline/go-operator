package operator

import (
	"github.com/operatoronline/go-operator/pkg/bus"
	"github.com/operatoronline/go-operator/pkg/channels"
	"github.com/operatoronline/go-operator/pkg/config"
)

func init() {
	channels.RegisterFactory("operator", func(cfg *config.Config, b *bus.MessageBus) (channels.Channel, error) {
		return NewOperatorChannel(cfg.Channels.Operator, b)
	})
}
