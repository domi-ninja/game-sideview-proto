package shooter

type GunType struct {
	bulletSize     float64
	bulletLife     int
	bulletSpeed    float64
	damage         int
	explosiveRange float64
	cooldown       int
}

var GunTypes = []*GunType{
	{
		bulletSize:     3,
		bulletLife:     20,
		bulletSpeed:    100,
		damage:         1,
		explosiveRange: 5,
		cooldown:       0,
	},
	{
		bulletSize:     5,
		bulletLife:     100,
		bulletSpeed:    20,
		damage:         100,
		explosiveRange: 20,
		cooldown:       20,
	},
}
