package contract

import (
	"embed"
	"regexp"
	"strings"
	"sync"
)

//go:embed skill/*.md
var skillFiles embed.FS

type SkillFile struct {
	Name string
	Text string
}

var skillPointer = regexp.MustCompile("(?m)^\\*\\*More in \\[`([a-z0-9-]+\\.md)`\\]\\(https://skill\\.whisk\\.run/([a-z0-9-]+\\.md)\\):\\*\\*.*$")

var SkillFiles = sync.OnceValue(func() []SkillFile {
	out := []SkillFile{}
	for _, m := range skillPointer.FindAllStringSubmatch(Skill, -1) {
		body, _ := skillFiles.ReadFile("skill/" + m[1])
		out = append(out, SkillFile{Name: m[1], Text: string(body)})
	}
	return out
})

func SkillFileNamed(name string) (string, bool) {
	for _, f := range SkillFiles() {
		if f.Name == name {
			return f.Text, f.Text != ""
		}
	}
	return "", false
}

func skillFileBody(text string) string {
	parts := strings.SplitN(text, "\n", 5)
	if len(parts) < 5 {
		return ""
	}
	return strings.TrimRight(parts[4], "\n")
}

func FullSkill() string {
	return skillPointer.ReplaceAllStringFunc(Skill, func(line string) string {
		text, _ := SkillFileNamed(skillPointer.FindStringSubmatch(line)[1])
		return skillFileBody(text)
	})
}
