package p4

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_CipherRequires(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v145 int32
	_ = v145
	var v216 int32
	_ = v216
	switch l0 - int32(192) {
	case 0:
		switch l1 - int32(3) {
		case 0:
			if l2 != int32(3) {
				v216 = int32(0)
			} else {
				v216 = int32(1)
			}
		case 1:
			if l2 != int32(3) {
				v216 = int32(0)
			} else {
				v216 = int32(1)
			}
		case 2:
			if l2 != int32(3) {
				v216 = int32(0)
			} else {
				v216 = int32(1)
			}
		case 3:
			if l2 != int32(2) {
				v216 = int32(0)
			} else {
				v216 = int32(1)
			}
		default:
			v216 = int32(0)
		case 5:
			if l2 != int32(2) {
				v216 = int32(0)
			} else {
				v216 = int32(1)
			}
		case 6:
			if l2 != int32(2) {
				v216 = int32(0)
			} else {
				v216 = int32(1)
			}
		case 7:
			if l2 != int32(2) {
				v216 = int32(0)
			} else {
				v216 = int32(1)
			}
		case 10:
			v216 = base.B2i32((l2-int32(3))&int32(-3) == int32(0))
		case 11:
			v216 = base.B2i32((l2-int32(3))&int32(-3) == int32(0))
		case 12:
			v216 = base.B2i32((l2-int32(3))&int32(-3) == int32(0))
		case 15:
			if l2 != 0 {
				v216 = int32(0)
			} else {
				v216 = int32(1)
			}
		case 16:
			if l2 != 0 {
				v216 = int32(0)
			} else {
				v216 = int32(1)
			}
		case 17:
			if l2 != 0 {
				v216 = int32(0)
			} else {
				v216 = int32(1)
			}
		case 32, 33:
			if l2 != int32(2) {
				v216 = int32(0)
			} else {
				v216 = int32(1)
			}
		case 34, 35:
			if l2&int32(-2) != int32(2) {
				v216 = int32(0)
			} else {
				v216 = int32(1)
			}
		case 36, 37:
			if l2 != 0 {
				v216 = int32(0)
			} else {
				v216 = int32(1)
			}
		case 38, 39:
			v216 = base.B2i32((l2-int32(3))&int32(-3) == int32(0))
		case 40:
			v216 = base.B2i32((l2-int32(2))&int32(-5) == int32(0))
		case 41:
			v216 = base.B2i32((l2-int32(2))&int32(-5) == int32(0))
		case 42:
			v216 = base.B2i32(l2 == int32(3)) | base.B2i32(l2 == int32(6))
		case 43:
			v216 = base.B2i32(l2 == int32(3)) | base.B2i32(l2 == int32(6))
		case 44:
			v216 = base.B2i32(l2 == int32(0)) | base.B2i32(l2 == int32(6))
		case 45:
			v216 = base.B2i32(l2 == int32(0)) | base.B2i32(l2 == int32(6))
		case 46:
			if base.Ui32(int32(7)) <= base.Ui32(l2) {
				v216 = int32(0)
			} else {
				v216 = int32(base.Ui32(int32(104)) >> (uint(l2) % 32))
			}
		case 47:
			if base.Ui32(int32(7)) <= base.Ui32(l2) {
				v216 = int32(0)
			} else {
				v216 = int32(base.Ui32(int32(104)) >> (uint(l2) % 32))
			}
		case 52:
			if l2 != int32(4) {
				v216 = int32(0)
			} else {
				v216 = int32(1)
			}
		case 55:
			if l2 != int32(4) {
				v216 = int32(0)
			} else {
				v216 = int32(1)
			}
		case 169, 171, 172:
			v216 = base.B2i32((l2-int32(2))&int32(-5) == int32(0))
		}
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15:
		v216 = int32(0)
	case 12:
		switch l1 - int32(168) {
		case 0:
			v216 = base.B2i32(l2 == int32(0)) | base.B2i32(l2 == int32(6))
		case 1:
			v216 = base.B2i32((l2-int32(2))&int32(-5) == int32(0))
		case 2:
			if base.Ui32(int32(7)) <= base.Ui32(l2) {
				v216 = int32(0)
			} else {
				v216 = int32(base.Ui32(int32(67)) >> (uint(l2) % 32))
			}
		case 3:
			v216 = base.B2i32(l2&int32(-3) == int32(4))
		case 4:
			v216 = base.B2i32(l2&int32(-3) == int32(4))
		case 5:
			if base.Ui32(int32(7)) <= base.Ui32(l2) {
				v216 = int32(0)
			} else {
				v216 = int32(base.Ui32(int32(82)) >> (uint(l2) % 32))
			}
		default:
			switch l1 - int32(19) {
			case 0:
				v216 = base.B2i32(l2 == int32(0)) | base.B2i32(l2 == int32(6))
			case 1:
				v216 = base.B2i32((l2-int32(2))&int32(-5) == int32(0))
			case 2:
				if base.Ui32(int32(7)) <= base.Ui32(l2) {
					v216 = int32(0)
				} else {
					v216 = int32(base.Ui32(int32(67)) >> (uint(l2) % 32))
				}
			default:
				v216 = int32(0)
			}
		}
	case 16:
		v145 = int32(1)
		if l1 != v145 {
			v216 = int32(0)
		} else {
			if l2 != int32(4) {
				v216 = int32(0)
			} else {
				v216 = v145
			}
		}
	default:
		switch l0 {
		case 0:
			switch l1 - int32(1) {
			case 0, 1, 58:
				if l2 != 0 {
					v216 = int32(0)
				} else {
					v216 = int32(1)
				}
			default:
				v216 = int32(0)
			case 9:
				if l2 != 0 {
					v216 = int32(0)
				} else {
					v216 = int32(1)
				}
			case 21:
				if base.Ui32(l2) < base.Ui32(int32(6)) {
					v216 = int32(base.Ui32(int32(35)) >> (uint(l2) % 32))
				} else {
					v216 = int32(0)
				}
			case 46:
				if l2 != 0 {
					v216 = int32(0)
				} else {
					v216 = int32(1)
				}
			case 50:
				if base.Ui32(int32(2)) <= base.Ui32(l2) {
					v216 = int32(0)
				} else {
					v216 = int32(1)
				}
			case 52:
				if l2 != 0 {
					v216 = int32(0)
				} else {
					v216 = int32(1)
				}
			case 56:
				if base.Ui32(int32(2)) <= base.Ui32(l2) {
					v216 = int32(0)
				} else {
					v216 = int32(1)
				}
			case 59:
				if l2 != 0 {
					v216 = int32(0)
				} else {
					v216 = int32(1)
				}
			case 60:
				if l2 != 0 {
					v216 = int32(0)
				} else {
					v216 = int32(1)
				}
			case 102:
				if base.Ui32(int32(2)) <= base.Ui32(l2) {
					v216 = int32(0)
				} else {
					v216 = int32(1)
				}
			case 106:
				if base.Ui32(int32(2)) <= base.Ui32(l2) {
					v216 = int32(0)
				} else {
					v216 = int32(1)
				}
			case 155, 156:
				v216 = base.B2i32(l2 == int32(0)) | base.B2i32(l2 == int32(6))
			case 157, 158:
				if base.Ui32(int32(7)) <= base.Ui32(l2) {
					v216 = int32(0)
				} else {
					v216 = int32(base.Ui32(int32(67)) >> (uint(l2) % 32))
				}
			}
		default:
			v216 = int32(0)
		case 19:
			v216 = base.B2i32(l2 == int32(6)) & base.B2i32(base.Ui32((l1-int32(1))&int32(255)) < base.Ui32(int32(5)))
		}
	}
	return v216 & int32(1)
}
func F_GetCipherNames(m *base.Module) int32 {
	return int32(18523008)
}
