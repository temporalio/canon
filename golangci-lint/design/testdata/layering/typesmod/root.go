// Package typesmod is the domain.
package typesmod

import "example.com/typesmod/sub"

// Item is an item.
var Item sub.Thing // want "domain declaration Item exposes types from example.com/typesmod/sub"
