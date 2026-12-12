// Package proto holds analyzers for protocol buffers.
//
// Analyzers
//
//   - core_api_no_proto: core interfaces and exported functions take and return POGOs, not protos
//   - proto_conversion_error: converting from proto to POGO returns an error
//   - proto_convert_location: proto-to-POGO conversion functions live in <component>/v1/convert.go
//   - proto_copy: do not copy protocol buffer messages by value.
//   - proto_equality: compare protocol buffer messages with proto.Equal.
//   - proto_getter: read protocol buffer fields through their getters.
//   - proto_import_edge: proto packages are imported only by v1 packages, gRPC servers and clients, and convert.go
//   - proto_time_unix_nanos: proto time fields convert only with time.Unix(0, ns) and t.UnixNano()
package proto
