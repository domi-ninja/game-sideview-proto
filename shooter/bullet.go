package shooter

func NewBullet(x, y, angle float64) *Bullet {
	return &Bullet{
		life:      100,
		destroyed: false,
		x:         x,
		y:         y,
		angle:     angle,
		speed:     500,
		ric:       0.5,
	}
}

// func (g *Game) CheckCollision(x, y float64) *CollResult {
// 	for _, b := range g.level.boxes {
// 		if x > b.X && x < b.X+BoxSize && y > b.Y && y < b.X+BoxSize {
// 			return &CollResult{
// 				box: b,
// 			}
// 		}
// 	}

// 	return nil
// }

// func (g *Game) UpdateBullets() {
// 	// Update bullets
// 	for i := len(g.bullets) - 1; i >= 0; i-- {
// 		bullet := g.bullets[i]

// 		bullet.prevX = bullet.x
// 		bullet.prevY = bullet.y

// 		dx := math.Cos(bullet.angle) * bullet.speed
// 		dy := math.Sin(bullet.angle) * bullet.speed

// 		steps := math.Ceil(bullet.speed / BoxSize)
// 		var step float64
// 		for step = 0; step < steps; step++ {
// 			f := step / steps
// 			x := bullet.x + dx*f
// 			y := bullet.y + dy*f

// 			collRes := g.CheckCollision(x, y)
// 			if collRes != nil {
// 				bullet.destroyed = true
// 				break
// 			}
// 		}

// 		if !bullet.destroyed {
// 			bullet.x += dx
// 			bullet.y += dy
// 		} else {
// 			bullet.x += dx * (step - 1) / steps
// 			bullet.y += dy * (step - 1) / steps
// 		}

// 		bullet.life--
// 		// Remove bullets that are off screen
// 		if bullet.life <= 0 {
// 			bullet.destroyed = true
// 		}
// 	}
// }
