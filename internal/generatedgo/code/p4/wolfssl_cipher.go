package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_get_cipher_list_ex(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	if l0 == int32(0) {
		return int32(0)
	} else {
		if l0 == int32(0) {
			v13 = int32(0)
		} else {
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
			v12 = F_GetCipherNameInternal(m, v10, v11)
			mBase = m.M
			v13 = v12
		}
		if v13 != 0 {
			if l1 != 0 {
				v15 = int32(0)
			} else {
				v15 = v13
			}
			return v15
		} else {
			v17 = int32(0)
			if l1 < v17 {
				v27 = v17
			} else {
				if int32(37) <= l1 {
					v27 = v17
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1<<(uint(int32(4))%32)+int32(18523008))), 0, 4)))
					v27 = v26
				}
			}
			return v27
		}
	}
}
func F_wolfSSL_get_cipher_name_iana_from_suite(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	v3 = int32(0)
	switch l0 {
	case 0:
		v43 = int32(1)
		switch l1 - int32(47) {
		case 0:
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523076, 0, 4)))
			v116 = v74
		case 1, 2, 3, 5, 7, 8, 9, 11, 12, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 57, 58, 59, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108:
			v76 = v43
			if l0 != int32(204) {
				if v76&base.B2i32(l1 == int32(22)) == int32(0) {
					v116 = int32(8776696)
				} else {
					v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
					v116 = v103
				}
			} else {
				switch l1 - int32(19) {
				case 0:
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
					v116 = v83
				case 1:
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
					v116 = v85
				case 2:
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
					v116 = v87
				default:
					switch l1 - int32(168) {
					case 0:
						v104 = int32(18523488)
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
						v116 = v107
					case 1:
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
						v116 = v111
					case 2:
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
						v116 = v109
					default:
						if v76&base.B2i32(l1 == int32(22)) == int32(0) {
							v116 = int32(8776696)
						} else {
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
							v116 = v103
						}
					}
				}
			}
		case 4:
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523108, 0, 4)))
			v116 = v70
		case 6:
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523092, 0, 4)))
			v116 = v72
		case 10:
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523124, 0, 4)))
			v116 = v68
		case 13:
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523236, 0, 4)))
			v116 = v66
		case 14:
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523252, 0, 4)))
			v116 = v64
		case 56:
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523268, 0, 4)))
			v116 = v62
		case 60:
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523284, 0, 4)))
			v116 = v60
		case 109:
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523300, 0, 4)))
			v116 = v58
		case 110:
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523316, 0, 4)))
			v116 = v56
		case 111:
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523332, 0, 4)))
			v116 = v54
		case 112:
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523348, 0, 4)))
			v116 = v52
		default:
			if l1 != int32(10) {
				v76 = v43
				if l0 != int32(204) {
					if v76&base.B2i32(l1 == int32(22)) == int32(0) {
						v116 = int32(8776696)
					} else {
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
						v116 = v103
					}
				} else {
					switch l1 - int32(19) {
					case 0:
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
						v116 = v83
					case 1:
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
						v116 = v85
					case 2:
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
						v116 = v87
					default:
						switch l1 - int32(168) {
						case 0:
							v104 = int32(18523488)
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
							v116 = v107
						case 1:
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
							v116 = v111
						case 2:
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
							v116 = v109
						default:
							if v76&base.B2i32(l1 == int32(22)) == int32(0) {
								v116 = int32(8776696)
							} else {
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
								v116 = v103
							}
						}
					}
				}
			} else {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523056, 4, 4)))
				v116 = v50
			}
		}
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		v76 = v3
		if l0 != int32(204) {
			if v76&base.B2i32(l1 == int32(22)) == int32(0) {
				v116 = int32(8776696)
			} else {
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
				v116 = v103
			}
		} else {
			switch l1 - int32(19) {
			case 0:
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
				v116 = v83
			case 1:
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
				v116 = v85
			case 2:
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
				v116 = v87
			default:
				switch l1 - int32(168) {
				case 0:
					v104 = int32(18523488)
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
					v116 = v107
				case 1:
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
					v116 = v111
				case 2:
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
					v116 = v109
				default:
					if v76&base.B2i32(l1 == int32(22)) == int32(0) {
						v116 = int32(8776696)
					} else {
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
						v116 = v103
					}
				}
			}
		}
	case 19:
		v17 = (l1 - int32(1)) & int32(255)
		if base.Ui32(int32(3)) <= base.Ui32(v17) {
			v116 = int32(8776696)
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17<<(uint(int32(2))%32)+int32(18526400))), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
			v116 = v27
		}
	default:
		if l0 != int32(192) {
			v76 = v3
			if l0 != int32(204) {
				if v76&base.B2i32(l1 == int32(22)) == int32(0) {
					v116 = int32(8776696)
				} else {
					v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
					v116 = v103
				}
			} else {
				switch l1 - int32(19) {
				case 0:
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
					v116 = v83
				case 1:
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
					v116 = v85
				case 2:
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
					v116 = v87
				default:
					switch l1 - int32(168) {
					case 0:
						v104 = int32(18523488)
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
						v116 = v107
					case 1:
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
						v116 = v111
					case 2:
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
						v116 = v109
					default:
						if v76&base.B2i32(l1 == int32(22)) == int32(0) {
							v116 = int32(8776696)
						} else {
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
							v116 = v103
						}
					}
				}
			}
		} else {
			v8 = l1 - int32(8)
			if base.Ui32(v8&int32(255)) < base.Ui32(int32(41)) {
				if base.I32_wrap_i64(int64(base.Ui64(int64(1759191768071))>>(uint(base.I64_extend_i32_u(v8))%64)))&int32(1) == int32(0) {
					v76 = v3
					if l0 != int32(204) {
						if v76&base.B2i32(l1 == int32(22)) == int32(0) {
							v116 = int32(8776696)
						} else {
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
							v116 = v103
						}
					} else {
						switch l1 - int32(19) {
						case 0:
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
							v116 = v83
						case 1:
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
							v116 = v85
						case 2:
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
							v116 = v87
						default:
							switch l1 - int32(168) {
							case 0:
								v104 = int32(18523488)
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
								v116 = v107
							case 1:
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
								v116 = v111
							case 2:
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
								v116 = v109
							default:
								if v76&base.B2i32(l1 == int32(22)) == int32(0) {
									v116 = int32(8776696)
								} else {
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
									v116 = v103
								}
							}
						}
					}
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8&int32(255)<<(uint(int32(2))%32)+int32(18526412))), 0, 4)))
					v104 = v42
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
					v116 = v107
				}
			} else {
				v76 = v3
				if l0 != int32(204) {
					if v76&base.B2i32(l1 == int32(22)) == int32(0) {
						v116 = int32(8776696)
					} else {
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
						v116 = v103
					}
				} else {
					switch l1 - int32(19) {
					case 0:
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
						v116 = v83
					case 1:
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
						v116 = v85
					case 2:
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
						v116 = v87
					default:
						switch l1 - int32(168) {
						case 0:
							v104 = int32(18523488)
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
							v116 = v107
						case 1:
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
							v116 = v111
						case 2:
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
							v116 = v109
						default:
							if v76&base.B2i32(l1 == int32(22)) == int32(0) {
								v116 = int32(8776696)
							} else {
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
								v116 = v103
							}
						}
					}
				}
			}
		}
	}
	return v116
}
