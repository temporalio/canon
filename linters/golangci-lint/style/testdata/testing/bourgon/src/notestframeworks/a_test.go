package notestframeworks

import (
	_ "github.com/franela/goblin"                // want "testing framework github.com/franela/goblin; use the standard testing package"
	_ "github.com/onsi/ginkgo/v2"                // want "testing framework github.com/onsi/ginkgo/v2"
	_ "github.com/onsi/gomega"                   // want "testing framework github.com/onsi/gomega"
	_ "github.com/smartystreets/goconvey/convey" // want "testing framework github.com/smartystreets/goconvey/convey"
	_ "github.com/stretchr/testify/require"
	_ "github.com/stretchr/testify/suite"
	_ "gopkg.in/check.v1" // want "testing framework gopkg.in/check.v1"
)
