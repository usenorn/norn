package notification

import "github.com/goforj/wire"

var Set = wire.NewSet(New, NewEmitter)
