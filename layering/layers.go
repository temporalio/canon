package layering

import (
	"errors"
	"fmt"
	"path"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

// layer is one architectural layer.
type layer struct {
	// Name names the layer in findings.
	Name string `json:"name"`
	// Paths match the module-relative paths of the layer's packages.
	Paths []rule.Glob `json:"paths"`
}

// layerSettings configures the rules about layered imports.
type layerSettings struct {
	// Layers lists the layers from the top, which may import every layer
	// below it, to the bottom.
	Layers []layer `json:"layers"`
}

// defaultLayers returns the layers of Kennedy's Service repository, whose
// dependency rule is api → app → business → foundation.
func defaultLayers() []layer {
	return []layer{
		{Name: "api", Paths: []rule.Glob{"api/**"}},
		{Name: "app", Paths: []rule.Glob{"app/**"}},
		{Name: "business", Paths: []rule.Glob{"business/**"}},
		{Name: "foundation", Paths: []rule.Glob{"foundation/**"}},
	}
}

// layersDoc says how the layers are configured, for the rules' Docs.
const layersDoc = "Layers come from the \"layers\" setting: a list from top to bottom of {\"name\", \"paths\"} " +
	"where paths are globs over module-relative package paths, by default api/**, app/**, business/** and " +
	"foundation/**, the layers of Kennedy's Service repository. A package belongs to the first layer whose " +
	"paths match it, so with overlapping layers the earlier one wins. A list with no layer, a layer without a " +
	"name or paths, or a malformed glob fails the analyzer."

// validateLayers rejects layers that would make the rules check nothing.
func validateLayers(layers []layer) error {
	if len(layers) == 0 {
		return setting.Invalid("layers", errors.New("lists no layer"))
	}
	for _, l := range layers {
		if l.Name == "" || len(l.Paths) == 0 {
			return setting.Invalid("layers", fmt.Errorf("layer %q needs a name and paths", l.Name))
		}
		if err := validateGlobs(l.Paths); err != nil {
			return setting.Invalid("layers", err)
		}
	}
	return nil
}

// validateGlobs reports the first malformed glob.
func validateGlobs(globs []rule.Glob) error {
	for _, glob := range globs {
		if err := glob.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// layerOf returns the index of the first layer a module-relative package path
// belongs to, or -1.
func (s layerSettings) layerOf(rel string) int {
	return slices.IndexFunc(s.Layers, func(l layer) bool { return rule.MatchAny(l.Paths, rel) })
}

// layeredImport is one import by a package in a layer.
type layeredImport struct {
	importer      string
	imported      string
	importerLayer int
	importedLayer int
	report        func(format string, args ...any)
}

// eachLayeredImport calls visit for every import in the package's source
// files when the package is in a layer.
func (s layerSettings) eachLayeredImport(pass *analysis.Pass, visit func(layeredImport)) {
	importer := syntax.RelativePackage(pass, pass.Pkg.Path())
	importerLayer := s.layerOf(importer)
	if importerLayer < 0 {
		return
	}
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		for _, spec := range file.Imports {
			imported := syntax.RelativePackage(pass, importPath(spec))
			visit(layeredImport{
				importer:      importer,
				imported:      imported,
				importerLayer: importerLayer,
				importedLayer: s.layerOf(imported),
				report:        func(format string, args ...any) { pass.Reportf(spec.Pos(), format, args...) },
			})
		}
	}
}

func newLayerDirection() *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: rule.AnalyzerName(layerDirectionID),
		Doc: syntax.Cite("imports go down the layers api, app, business, foundation, never up\n\n"+
			"Flags an import, in non-test files, of a package in a layer above the importing "+
			"package's layer. "+layersDoc, catalog(), layerDirectionID),
	}
	configured := setting.Validated(analyzer, layerSettings{Layers: defaultLayers()}, func(s layerSettings) error {
		return validateLayers(s.Layers)
	})
	analyzer.Run = setting.Run(configured, func(pass *analysis.Pass, settings layerSettings) {
		settings.eachLayeredImport(pass, func(imp layeredImport) {
			if imp.importedLayer >= 0 && imp.importedLayer < imp.importerLayer {
				imp.report("%s, in layer %s, imports %s from the higher layer %s",
					imp.importer, settings.Layers[imp.importerLayer].Name, imp.imported, settings.Layers[imp.importedLayer].Name)
			}
		})
	})
	return analyzer
}

// sameLayerSettings configures no-same-layer-imports.
type sameLayerSettings struct {
	// Layers are configured as for the other layer rules.
	Layers []layer `json:"layers"`
	// Shared match the module-relative paths of the support packages that
	// other packages of their layer import.
	Shared []rule.Glob `json:"shared"`
}

// defaultShared returns the support packages of Kennedy's Service
// repository: each layer's sdk directory holds "shared support packages".
func defaultShared() []rule.Glob {
	return []rule.Glob{"**/sdk/**"}
}

func newSameLayer() *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: rule.AnalyzerName(sameLayerID),
		Doc: syntax.Cite("packages in the same layer do not import each other\n\n"+
			"Flags an import, in non-test files, of a different package in the same layer whose "+
			"module-relative path has the same parent directory. Not flagged: an import of a shared "+
			"support package, whose module-relative path matches a glob of the \"shared\" setting, by "+
			"default **/sdk/**, as the Service repository's app/sdk and business/sdk hold the support "+
			"packages its other packages import. "+layersDoc, catalog(), sameLayerID),
	}
	configured := setting.Validated(analyzer, sameLayerSettings{Layers: defaultLayers(), Shared: defaultShared()}, func(s sameLayerSettings) error {
		if err := validateLayers(s.Layers); err != nil {
			return err
		}
		if err := validateGlobs(s.Shared); err != nil {
			return setting.Invalid("shared", err)
		}
		return nil
	})
	analyzer.Run = setting.Run(configured, func(pass *analysis.Pass, settings sameLayerSettings) {
		layers := layerSettings{Layers: settings.Layers}
		layers.eachLayeredImport(pass, func(imp layeredImport) {
			if imp.importedLayer == imp.importerLayer && path.Dir(imp.imported) == path.Dir(imp.importer) &&
				!rule.MatchAny(settings.Shared, imp.imported) {
				imp.report("%s imports %s from the same level of layer %s; packages in one layer must not import each other",
					imp.importer, imp.imported, settings.Layers[imp.importerLayer].Name)
			}
		})
	})
	return analyzer
}

// foundationSettings configures foundation-no-logging.
type foundationSettings struct {
	// Layers are configured as for the other layer rules.
	Layers []layer `json:"layers"`
	// Foundation names the layer that must not log.
	Foundation string `json:"foundation"`
	// Logging lists the import paths, and path prefixes, of logging packages.
	Logging []string `json:"logging"`
}

func newFoundationLogging() *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: rule.AnalyzerName(foundationLoggingID),
		Doc: syntax.Cite("foundation packages do not log\n\n"+
			"In packages of the layer named by the \"foundation\" setting (default \"foundation\"), "+
			"flags non-test imports of logging packages: those listed in the \"logging\" setting, as import "+
			"paths or module-relative paths, and their subpackages. By default they are log, log/slog, zap, "+
			"logrus, zerolog, go-kit/log and foundation/logger, the Service repository's own logging package. "+
			"A logging package itself is not checked: the Service repository's foundation/logger wraps "+
			"log/slog so that the other packages can take a logger, rather than log. A \"foundation\" "+
			"naming no layer fails the analyzer. "+layersDoc, catalog(), foundationLoggingID),
	}
	defaults := foundationSettings{Layers: defaultLayers(), Foundation: "foundation", Logging: syntax.DefaultLogging()}
	configured := setting.Validated(analyzer, defaults, func(s foundationSettings) error {
		if err := validateLayers(s.Layers); err != nil {
			return err
		}
		if !slices.ContainsFunc(s.Layers, func(l layer) bool { return l.Name == s.Foundation }) {
			return setting.Invalid("foundation", fmt.Errorf("names no layer: %q", s.Foundation))
		}
		return nil
	})
	analyzer.Run = setting.Run(configured, func(pass *analysis.Pass, settings foundationSettings) {
		layers := layerSettings{Layers: settings.Layers}
		layers.eachLayeredImport(pass, func(imp layeredImport) {
			if layers.Layers[imp.importerLayer].Name == settings.Foundation && syntax.MatchesPackage(imp.imported, settings.Logging) &&
				!syntax.MatchesPackage(imp.importer, settings.Logging) {
				imp.report("foundation package imports logging package %s; foundation packages must not log", imp.imported)
			}
		})
	})
	return analyzer
}
