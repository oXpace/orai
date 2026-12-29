package scaffold

import (
	"os"
	"path/filepath"
)

// SkillFiles are the skill's files and the template each is written from. The entry is
// read on every mail notification, so what is needed less often (finding documents and
// code, diagnosis and recovery) sits in references it points to.
var SkillFiles = []struct{ Rel, Template string }{
	{Skill, "skill.md"},
	{SkillDir + "/references/messages.md", "skill-messages.md"},
	{SkillDir + "/references/roles.md", "skill-roles.md"},
	{SkillDir + "/references/search.md", "skill-search.md"},
	{SkillDir + "/references/diagnosis.md", "skill-diagnosis.md"},
	{SkillDir + "/agents/openai.yaml", "skill-openai.yaml"},
}

// LinkedSkill reports the link target when SkillDir is a symbolic link: something else
// (mise `[skills]`, say) manages the skill there, often in a cache other projects share.
// setup then writes no skill file through it.
func LinkedSkill(root string) (string, bool) {
	p := filepath.Join(root, filepath.FromSlash(SkillDir))
	if fi, err := os.Lstat(p); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		return "", false
	}
	target, _ := os.Readlink(p)
	return target, true
}

// StaleLinkedSkill lists the skill files that, read through a linked SkillDir, are not
// what this Orai generates.
func StaleLinkedSkill(root string) []string {
	var stale []string
	for _, file := range SkillFiles {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file.Rel)))
		if err != nil || string(data) != Template(file.Template) {
			stale = append(stale, file.Rel)
		}
	}
	return stale
}

// RetiredSkillFiles are skill files an older Orai generated and this one no longer
// does: the OpenSpec workflow copy and its notice (OpenSpec's own skills own those
// steps now). setup moves them into its backup when they still carry the mark.
var RetiredSkillFiles = []string{
	SkillDir + "/references/workflow.md",
	SkillDir + "/references/openspec-license.txt",
}
