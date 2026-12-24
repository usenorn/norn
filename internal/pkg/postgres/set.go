package postgres

import "github.com/goforj/wire"

var Set = wire.NewSet(New, NewUnbounded)
