package contract

import _ "embed"

const Version = 1

//go:embed whisk.schema.json
var ManifestSchema []byte

//go:embed graph.schema.json
var GraphSchema []byte

//go:embed webhook-presets.yaml
var PresetsYAML []byte

//go:embed SKILL.md
var Skill string

//go:embed errors.md
var ErrorsDoc string

//go:embed doctor-rules.md
var DoctorRulesDoc string

//go:embed headers.md
var HeadersDoc string

//go:embed workflows.md
var WorkflowsDoc string

//go:embed environment.md
var EnvironmentDoc string
