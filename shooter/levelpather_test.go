package shooter

import (
	"log"
	"testing"
)

func TestNavPointsFromTrail(t *testing.T) {

	trail := &pos{
		0, 0, &pos{
			1, 0, &pos{
				2, 0, &pos{
					2, 1, &pos{
						3, 2, &pos{},
					},
				},
			},
		},
	}

	points := navPointsFromTrail(trail)
	log.Println(points)
}
