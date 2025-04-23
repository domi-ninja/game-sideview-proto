package shooter

type Fighter struct {
}

func (g *Game) SpawnEnemies() {
	for _, box := range g.level.boxes {
		if box.tt.HasFlag(TTF_SpawnEnemy) {
			g.enemiesHolder.AddEntity(
				NewEnemy(*box.pos),
			)
		}
	}
}

func (g *Game) UpdateEnemies() {
	for _, e := range g.enemiesHolder.entities {

		e.data.SpawnBullet(g, *g.player.box.pos)
	}
}
