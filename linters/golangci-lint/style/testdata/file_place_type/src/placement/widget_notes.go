//go:build go1.18

package placement

type Widget struct{} // want "type Widget belongs in widget.go"

func (Widget) Render() {}
