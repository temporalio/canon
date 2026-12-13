package v1

import api "project/api/convertloc/v1"

type Status struct{ ID string }

func FromProto(p *api.Status) (Status, error) { return Status{}, nil }
