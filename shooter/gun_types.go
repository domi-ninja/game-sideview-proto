package shooter

type GunType struct {
	bulletLife     int
	bulletSpeed    float64
	damage         int
	explosiveRange float64
	cooldown       int
}

var GunTypes = []GunType{
	{
		bulletLife:     200,
		bulletSpeed:    100,
		damage:         1,
		explosiveRange: 1,
		cooldown:       0,
	},
	{
		bulletLife:     1000,
		bulletSpeed:    5,
		damage:         100,
		explosiveRange: 20,
		cooldown:       20,
	},
}
