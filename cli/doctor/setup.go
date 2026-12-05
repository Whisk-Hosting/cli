package doctor

const shopSetupPath = "/admin/whisk/setup"

func w176(r Repo, _ Context) outcome {
	m := r.Manifest
	if m.Commerce != "medusa" || (m.Admin != nil && m.Admin.Setup != "") {
		return outcome{}
	}
	return one("W176", manifestFile, yamlLine(r.ManifestNode, "/commerce"),
		"The shop names no setup list, so whisk deploy cannot say what the business still has to give before it takes orders; add admin.setup: "+shopSetupPath+" to whisk.yaml.")
}
