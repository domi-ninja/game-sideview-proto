package shooter

type GunType struct {
	name           string
	bulletSize     float64
	bulletLife     int
	bulletSpeed    float64
	tileDamage     int
	explosiveRange float64
	cooldown       int
	punchPoints    int
}

var GunTypes = []*GunType{
	{
		name:           "paintball machine gun",
		bulletSize:     3,
		bulletLife:     20,
		bulletSpeed:    100,
		tileDamage:     1,
		explosiveRange: 10,
		cooldown:       5,
	},
	{
		name:           "HE grenade launcher",
		bulletSize:     5,
		bulletLife:     100,
		bulletSpeed:    30,
		tileDamage:     100,
		explosiveRange: 20,
		cooldown:       20,
		punchPoints:    0,
	},
	{
		name:           "anti tank sniper rifle",
		bulletSize:     3,
		bulletLife:     1000,
		bulletSpeed:    200,
		tileDamage:     100,
		explosiveRange: 10,
		cooldown:       20,
		punchPoints:    500,
	},
	{
		name:           "c4",
		bulletSize:     10,
		bulletLife:     1000,
		bulletSpeed:    20,
		tileDamage:     1000,
		explosiveRange: 100,
		cooldown:       100,
		punchPoints:    0,
	},
}
