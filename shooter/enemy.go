package shooter

type Fighter struct {
}

func (g *Game) SpawnEnemies() {
	for _, box := range g.level.boxes {
		if box.tt.HasFlag(TTF_SpawnDefender) {
			g.enemiesHolder.AddEntity(
				NewEnemy(*box.pos),
			)
		}
	}
}

func (g *Game) UpdateEnemies() {

}
