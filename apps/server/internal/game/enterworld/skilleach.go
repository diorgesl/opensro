/*
===========================================================================

skilleach.go - a whole-table walk of the skill rows

The PVP shard (port-only, not native) teaches a new character every
skill of its masteries, so it reads every row rather than one by id.
Kept apart from skilldata.go, which owns the load and the keyed lookups.

===========================================================================
*/

package enterworld

/*
================
EachSkill

Visits every loaded row. The PVP shard reads the whole table to learn a
new character every skill of its masteries (pvpserver/pvpcharacter).
================
*/
func (t *TextdataSkills) EachSkill(visit func(row SkillRow)) {
	t.once.Do(t.load)
	for _, row := range t.rows.values() {
		visit(row)
	}
}
