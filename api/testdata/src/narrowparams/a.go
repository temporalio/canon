package narrowparams

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

func write(file *os.File) { // want `file is a \*os\.File but only used through an interface; accept the interface`
	_, _ = file.Write(nil)
	_ = file.Close()
}

func dump(buffer *bytes.Buffer) error { // want `buffer is a \*bytes\.Buffer but only used through an interface`
	_, err := fmt.Fprintln(buffer, "x")
	return err
}

// Writes to an in-memory buffer never fail. A function that relies on that
// and discards their errors would leave them unhandled with io.Writer.

func appendKey(builder *strings.Builder, value string) {
	_, _ = builder.Write([]byte{1})
	builder.WriteString(value)
}

func appendText(builder *strings.Builder) {
	fmt.Fprintf(builder, "%d", 1)
}

func appendBuffer(buffer *bytes.Buffer) {
	_, _ = buffer.WriteString("x")
}

func keepsError(builder *strings.Builder) (err error) { // want `builder is a \*strings\.Builder but only used through an interface`
	_, err = builder.WriteString("x")
	return err
}

func halfKept(builder *strings.Builder) error { // want `builder is a \*strings\.Builder but only used through an interface`
	_, err := builder.WriteString("x")
	return err
}

func indexed(builder *strings.Builder, results []error) { // want `builder is a \*strings\.Builder but only used through an interface`
	_, results[0] = builder.WriteString("x")
}

func readDropped(buffer *bytes.Buffer) { // want `buffer is a \*bytes\.Buffer but only used through an interface`
	buffer.Read(nil)
}

func noError(builder *strings.Builder) { // want `builder is a \*strings\.Builder but only used through an interface`
	discard(builder)
}

func discard(io.Writer) {}

func counted(builder *strings.Builder) { // want `builder is a \*strings\.Builder but only used through an interface`
	_ = count(builder)
}

func count(io.Writer) int { return 0 }

func deferred(builder *strings.Builder) { // want `builder is a \*strings\.Builder but only used through an interface`
	defer builder.WriteString("x")
}

func fileDropped(file *os.File) { // want `file is a \*os\.File but only used through an interface`
	file.Write(nil)
}

func name(file *os.File) string { return file.Name() }

func unused(builder *strings.Builder) {}

func both(builder *strings.Builder) {
	_, _ = builder.WriteString("x")
	_ = builder.Len()
}

func pass(reader *bufio.Reader) { consume(reader) }

func consume(reader *bufio.Reader) { _, _ = reader.Read(nil) } // want `reader is a \*bufio\.Reader but only used through an interface`

func convert(reader *strings.Reader) { _ = io.Reader(reader) }

func assign(file *os.File) {
	other := file
	_ = other
}

func several(first, second *os.File) { // want `first is a \*os\.File but only used through an interface`
	_ = first.Close()
	_ = second.Fd()
}

func notIO(count int) {}

func sink(writers ...io.Writer) {}

func fanout(file *os.File) { // want `file is a \*os\.File but only used through an interface`
	sink(file)
}
