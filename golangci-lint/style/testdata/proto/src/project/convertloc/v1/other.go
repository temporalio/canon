package v1

import api "project/api/convertloc/v1"

func FromProtoElsewhere(p *api.Status) (Status, error) { return Status{ID: p.Name}, nil } // want "move conversion FromProtoElsewhere"
