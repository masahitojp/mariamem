package p1

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_NIDToEccEnum(m *base.Module, l0 int32) int32 {
	var v63 int32
	_ = v63
	switch l0 - int32(704) {
	case 0:
		return int32(8)
	case 1:
		return int32(9)
	case 2:
		return int32(10)
	case 3:
		return int32(11)
	case 4:
		return int32(17)
	case 5:
		return int32(12)
	case 6:
		return int32(13)
	case 7:
		return int32(18)
	case 8:
		return int32(19)
	case 9:
		return int32(14)
	case 10:
		return int32(20)
	case 11:
		return int32(15)
	case 12:
		return int32(16)
	default:
		switch l0 - int32(409) {
		case 0:
			v63 = int32(1)
			return v63
		case 1:
			return int32(2)
		case 2:
			return int32(3)
		case 3:
			return int32(4)
		case 4:
			return int32(5)
		case 5, 7, 8:
			v63 = int32(-1)
			return v63
		case 6:
			return int32(7)
		case 9:
			return int32(6)
		default:
			switch l0 - int32(921) {
			case 0:
				return int32(21)
			default:
				v63 = int32(-1)
				return v63
			case 2:
				return int32(22)
			case 4:
				return int32(23)
			case 6:
				return int32(24)
			case 8:
				return int32(25)
			case 10:
				return int32(26)
			case 12:
				return int32(27)
			}
		}
	}
}
