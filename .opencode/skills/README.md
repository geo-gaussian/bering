# 🧰 Project Skills

This directory holds repository-owned agent workflows for Bering. The
repository-specific `cli-command` skill remains here; managed Spec Kit assets
remain in `.github/skills/` and are not edited here.

Portable process and document-style skills were extracted to their owning
modules and installed as managed copies under `.agents/skills/`:

- `.agents/skills/sdd-template-spec-kit-workflow/SKILL.md`
- `.agents/skills/sdd-template-pull-request-lifecycle/SKILL.md`
- `.agents/skills/sdd-template-ticket-audit/SKILL.md`
- `.agents/skills/joyce-docs-compatibility/SKILL.md`

Those copies are owned by `geo-gaussian/sdd-template` and `geo-gaussian/joyce`;
do not edit them locally. Propose changes in the owning module and update the
installed copy through a reviewed module pin change.
