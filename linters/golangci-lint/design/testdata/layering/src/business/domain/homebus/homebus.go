package homebus

import "business/domain/userbus" // want `business/domain/homebus imports business/domain/userbus from the same level of layer business; packages in one layer must not import each other`

var Value = userbus.Value
