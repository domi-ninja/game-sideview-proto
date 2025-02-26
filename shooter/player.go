package shooter

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/qmuntal/stateless"
	"log"
	"math"
)

type Player struct {
	x, y       float64
	angle      float64
	shotCool   float64
	velY, velX float64
	grounded   bool

	newX, newY float64

	onInput      func()
	stateMachine *stateless.StateMachine
}

const (
	idle = iota
	moving
)

func NewPlayer(onInput func()) *Player {

	p := &Player{
		onInput: onInput,
	}
	p.stateMachine = p.NewPlayerStateMachine()

	return p
}

func (p *Player) NewPlayerStateMachine() *stateless.StateMachine {
	sm := stateless.NewStateMachine(idle)
	sm.Configure(idle).Permit(p.onInput, moving)

	//sm.Configure(stateRinging).
	//	OnEntryFrom(triggerCallDialed, func(_ context.Context, args ...any) error {
	//		onDialed(args[0].(string))
	//		return nil
	//	}).
	//	Permit(triggerCallConnected, stateConnected)
	//
	//sm.Configure(stateConnected).
	//	OnEntry(func(_ context.Context, _ ...any) error {
	//		startCallTimer()
	//		return nil
	//	}).
	//	OnExit(func(_ context.Context, _ ...any) error {
	//		stopCallTimer()
	//		return nil
	//	}).
	//	Permit(triggerLeftMessage, stateOffHook).
	//	Permit(triggerPlacedOnHold, stateOnHold)
	//
	//// ...

	//sm.Fire(triggerCallDialed, "qmuntal")
	return sm
}

func (g *Game) UpdatePlayer(mouseX, mouseY int) {

	// Calculate player angle based on mouse position
	dx := float64(mouseX) - g.player.x
	dy := float64(mouseY) - g.player.y
	g.player.angle = math.Atan2(dy, dx)

	// Apply gravity and vertical movement
	g.player.velY += gravity
	// Box collision detection
	g.player.grounded = false

	var newX float64
	var newY float64

	steps := int(math.Ceil(math.Max(g.player.velY/float64(BoxSize), g.player.velX/float64(BoxSize))))
	log.Print(steps)
	for step := 0; step < steps; step++ {
		f := (float64(step) + 1) / float64(steps)
		log.Print(f)

		newY = g.player.y + g.player.velY*f
		newX = g.player.x + g.player.velX*f

		g.player.newY = newY
		g.player.newX = newX

		coll := false

		for _, box := range g.level.boxes {
			box.topColl = false
			box.botColl = false

			playerLeft := newX - playerSizeX/2
			playerRight := newX + playerSizeX/2
			playerTop := newY - playerSizeY/2
			playerBottom := newY + playerSizeY/2

			// Check if player overlaps with box
			if playerBottom > box.Y && playerTop < box.Y+BoxSize && playerRight > box.X && playerLeft < box.X+BoxSize {
				coll = true
				if g.player.velY > 0 && playerBottom >= box.Y {
					// Landing on top of box
					newY = box.Y - playerSizeY/2
					g.player.velY = 0
					g.player.grounded = true
					box.topColl = true
				} else if g.player.velY < 0 && g.player.y-playerSizeY/2 >= box.Y+BoxSize {
					// // Hitting bottom of box
					newY = box.Y + BoxSize + playerSizeY/2
					g.player.velY = 0
					box.botColl = true
				}

				// if playerRight > box.X {
				// 	newX = box.X - playerSizeX/2 - 10
				// 	g.player.velX = 0
				// }
				// if playerLeft < box.X+BoxSize {
				// 	newX = box.X + BoxSize + playerSizeX/2 + 10
				// 	g.player.velX = 0
				// }

			}
		}

		if coll {
			break
		}
	}

	g.player.x = newX
	g.player.y = newY

	// Jump when space is pressed and player is grounded
	if ebiten.IsKeyPressed(ebiten.KeySpace) && g.player.grounded {
		g.player.velY = jumpForce
		g.player.grounded = false
	}

	// Horizontal movement
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		g.player.velX -= playerSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		g.player.velX += playerSpeed
	}
	g.player.velX *= 0.9

	// Update shooting with delay
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && g.player.shotCool <= 0 {
		g.SpawnBullet(g.player.x, g.player.y, g.player.angle)
		g.player.shotCool = fireDelayFrames
	}
	if g.player.shotCool > 0 {
		g.player.shotCool--
	}

}
