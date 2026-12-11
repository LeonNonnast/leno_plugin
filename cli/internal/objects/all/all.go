// Package all bindet alle Objekttypen ein. Ein neuer Typ ist ein Ordner
// unter internal/objects/ und eine Zeile hier.
package all

import (
	_ "github.com/LeonNonnast/my-plugins/cli/internal/objects/adr"
	_ "github.com/LeonNonnast/my-plugins/cli/internal/objects/architecture"
	_ "github.com/LeonNonnast/my-plugins/cli/internal/objects/changelog"
	_ "github.com/LeonNonnast/my-plugins/cli/internal/objects/component"
	_ "github.com/LeonNonnast/my-plugins/cli/internal/objects/concept"
	_ "github.com/LeonNonnast/my-plugins/cli/internal/objects/discovery"
	_ "github.com/LeonNonnast/my-plugins/cli/internal/objects/feature"
	_ "github.com/LeonNonnast/my-plugins/cli/internal/objects/intent"
	_ "github.com/LeonNonnast/my-plugins/cli/internal/objects/note"
)
