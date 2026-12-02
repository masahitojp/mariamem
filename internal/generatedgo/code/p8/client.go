package p8

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_VerifyClientSuite(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v146 int32
	_ = v146
	var v217 int32
	_ = v217
	switch l1 - int32(192) {
	case 0:
		switch l2 - int32(3) {
		case 0:
			v217 = int32(0)
		case 1:
			v217 = int32(0)
		case 2:
			v217 = int32(0)
		case 3:
			v217 = int32(0)
		default:
			v217 = int32(0)
		case 5:
			v217 = int32(0)
		case 6:
			v217 = int32(0)
		case 7:
			v217 = int32(0)
		case 10:
			v217 = int32(0)
		case 11:
			v217 = int32(0)
		case 12:
			v217 = int32(0)
		case 15:
			v217 = int32(0)
		case 16:
			v217 = int32(0)
		case 17:
			v217 = int32(0)
		case 32, 33:
			v217 = int32(0)
		case 34, 35:
			v217 = int32(0)
		case 36, 37:
			v217 = int32(0)
		case 38, 39:
			v217 = int32(0)
		case 40:
			v217 = int32(0)
		case 41:
			v217 = int32(0)
		case 42:
			v217 = int32(0)
		case 43:
			v217 = int32(0)
		case 44:
			v217 = int32(0)
		case 45:
			v217 = int32(0)
		case 46:
			v217 = int32(6)
		case 47:
			v217 = int32(6)
		case 52:
			v217 = int32(1)
		case 55:
			v217 = int32(1)
		case 169, 171, 172:
			v217 = int32(0)
		}
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15:
		v217 = int32(0)
	case 12:
		switch l2 - int32(168) {
		case 0:
			v217 = int32(0)
		case 1:
			v217 = int32(0)
		case 2:
			v217 = int32(4)
		case 3:
			v217 = int32(1)
		case 4:
			v217 = int32(1)
		case 5:
			v217 = int32(5)
		default:
			switch l2 - int32(19) {
			case 0:
				v217 = int32(0)
			case 1:
				v217 = int32(0)
			case 2:
				v217 = int32(4)
			default:
				v217 = int32(0)
			}
		}
	case 16:
		v146 = int32(1)
		if l2 != v146 {
			v217 = int32(0)
		} else {
			v217 = v146
		}
	default:
		switch l1 {
		case 0:
			switch l2 - int32(1) {
			case 0, 1, 58:
				v217 = int32(0)
			default:
				v217 = int32(0)
			case 9:
				v217 = int32(0)
			case 21:
				v217 = int32(2)
			case 46:
				v217 = int32(0)
			case 50:
				v217 = int32(0)
			case 52:
				v217 = int32(0)
			case 56:
				v217 = int32(0)
			case 59:
				v217 = int32(0)
			case 60:
				v217 = int32(0)
			case 102:
				v217 = int32(0)
			case 106:
				v217 = int32(0)
			case 155, 156:
				v217 = int32(0)
			case 157, 158:
				v217 = int32(4)
			}
		default:
			v217 = int32(0)
		case 19:
			v217 = int32(0) & base.B2i32(base.Ui32((l2-int32(1))&int32(255)) < base.Ui32(int32(5)))
		}
	}
	return v217&int32(1) ^ int32(1)
}
func F_get_client_errmsgs(m *base.Module, l0 int32) int32 {
	return int32(18548384)
}
