package shooter

//func TestCoords(t *testing.T) {
//	const val = 123
//	level := NewLevel(4, 3)
//	level.data[level.Pos(3, 2)] = &TT{
//		flags: val,
//	}
//	if level.data[11].flags != val {
//		t.Fatalf("level.data[11]=%d", level.data[11])
//	}
//
//	if len(level.data) != 12 {
//		t.Fatalf("len(level.data)=%d", len(level.data))
//	}
//}
//
//func TestFromImage(t *testing.T) {
//	level := LevelFromImage("../levels/1.png")
//
//	found := false
//	for _, d := range level.data {
//		if d != nil && d.flags != 0 {
//			found = true
//		}
//	}
//	if found != true {
//		t.Fatal("level loading from image added nothing")
//	}
//}
