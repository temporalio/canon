package style

const routesFileID = "routes-file"

const middlewareShapeID = "middleware-shape"

const jsonHelpersID = "json-helpers"

const defaultRoutes = "routes.go"

// routesSettings configures the name of the routes file.
type routesSettings struct {
	File string `json:"file"`
}
