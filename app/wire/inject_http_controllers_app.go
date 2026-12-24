// App-owned Wire injector. EDIT THIS FILE.
// Add HTTP controller providers here, or use `forj make:controller`.

package wire

import (
	"github.com/goforj/wire"

	"example.com/mvpci/internal/hello"
)

// appHttpControllerSet provides all HTTP route controllers.
var appHttpControllerSet = wire.NewSet(

	hello.NewController,
)
