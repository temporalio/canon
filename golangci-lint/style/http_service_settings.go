package style

const routesFileID = "http-routes-file"

const middlewareShapeID = "http-middleware-shape"

const jsonHelpersID = "http-json-helpers"

const defaultRoutes = "routes.go"

// routesSettings configures the name of the routes file.
type routesSettings struct {
	File string `json:"file"`
}
