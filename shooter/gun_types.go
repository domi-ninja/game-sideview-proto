package shooter

type GunType struct {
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
		bulletSize:     3,
		bulletLife:     20,
		bulletSpeed:    100,
		tileDamage:     1,
		explosiveRange: 5,
		cooldown:       5,
	},
	{
		bulletSize:     5,
		bulletLife:     100,
		bulletSpeed:    20,
		tileDamage:     100,
		explosiveRange: 20,
		cooldown:       20,
	},
	{
		bulletSize:     3,
		bulletLife:     1000,
		bulletSpeed:    200,
		tileDamage:     1000,
		explosiveRange: 10,
		cooldown:       20,
		punchPoints:    1000,
	},
}
