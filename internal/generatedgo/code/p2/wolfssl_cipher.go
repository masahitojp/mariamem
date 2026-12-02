package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_get_cipher(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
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
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 1))) = uint8(v7)
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 181, 1))) = uint8(v9)
		v11 = int32(0)
		switch v7 {
		case 0:
			v51 = int32(1)
			switch v9 - int32(47) {
			case 0:
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18520900, 0, 4)))
				v124 = v82
			case 1, 2, 3, 5, 7, 8, 9, 11, 12, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 57, 58, 59, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108:
				v84 = v51
				if v7 != int32(204) {
					if v84&base.B2i32(v9 == int32(22)) == int32(0) {
						v124 = int32(8776401)
					} else {
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521408, 4, 4)))
						v124 = v111
					}
				} else {
					switch v9 - int32(19) {
					case 0:
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521364, 0, 4)))
						v124 = v91
					case 1:
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521380, 0, 4)))
						v124 = v93
					case 2:
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521396, 0, 4)))
						v124 = v95
					default:
						switch v9 - int32(168) {
						case 0:
							v112 = int32(18521312)
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4)))
							v124 = v115
						case 1:
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521332, 0, 4)))
							v124 = v119
						case 2:
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521348, 0, 4)))
							v124 = v117
						default:
							if v84&base.B2i32(v9 == int32(22)) == int32(0) {
								v124 = int32(8776401)
							} else {
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521408, 4, 4)))
								v124 = v111
							}
						}
					}
				}
			case 4:
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18520932, 0, 4)))
				v124 = v78
			case 6:
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18520916, 0, 4)))
				v124 = v80
			case 10:
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18520948, 0, 4)))
				v124 = v76
			case 13:
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521060, 0, 4)))
				v124 = v74
			case 14:
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521076, 0, 4)))
				v124 = v72
			case 56:
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521092, 0, 4)))
				v124 = v70
			case 60:
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521108, 0, 4)))
				v124 = v68
			case 109:
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521124, 0, 4)))
				v124 = v66
			case 110:
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521140, 0, 4)))
				v124 = v64
			case 111:
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521156, 0, 4)))
				v124 = v62
			case 112:
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521172, 0, 4)))
				v124 = v60
			default:
				if v9 != int32(10) {
					v84 = v51
					if v7 != int32(204) {
						if v84&base.B2i32(v9 == int32(22)) == int32(0) {
							v124 = int32(8776401)
						} else {
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521408, 4, 4)))
							v124 = v111
						}
					} else {
						switch v9 - int32(19) {
						case 0:
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521364, 0, 4)))
							v124 = v91
						case 1:
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521380, 0, 4)))
							v124 = v93
						case 2:
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521396, 0, 4)))
							v124 = v95
						default:
							switch v9 - int32(168) {
							case 0:
								v112 = int32(18521312)
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4)))
								v124 = v115
							case 1:
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521332, 0, 4)))
								v124 = v119
							case 2:
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521348, 0, 4)))
								v124 = v117
							default:
								if v84&base.B2i32(v9 == int32(22)) == int32(0) {
									v124 = int32(8776401)
								} else {
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521408, 4, 4)))
									v124 = v111
								}
							}
						}
					}
				} else {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18520880, 4, 4)))
					v124 = v58
				}
			}
		case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
			v84 = v11
			if v7 != int32(204) {
				if v84&base.B2i32(v9 == int32(22)) == int32(0) {
					v124 = int32(8776401)
				} else {
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521408, 4, 4)))
					v124 = v111
				}
			} else {
				switch v9 - int32(19) {
				case 0:
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521364, 0, 4)))
					v124 = v91
				case 1:
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521380, 0, 4)))
					v124 = v93
				case 2:
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521396, 0, 4)))
					v124 = v95
				default:
					switch v9 - int32(168) {
					case 0:
						v112 = int32(18521312)
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4)))
						v124 = v115
					case 1:
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521332, 0, 4)))
						v124 = v119
					case 2:
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521348, 0, 4)))
						v124 = v117
					default:
						if v84&base.B2i32(v9 == int32(22)) == int32(0) {
							v124 = int32(8776401)
						} else {
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521408, 4, 4)))
							v124 = v111
						}
					}
				}
			}
		case 19:
			v25 = (v9 - int32(1)) & int32(255)
			if base.Ui32(int32(3)) <= base.Ui32(v25) {
				v124 = int32(8776401)
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25<<(uint(int32(2))%32)+int32(18524224))), 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
				v124 = v35
			}
		default:
			if v7 != int32(192) {
				v84 = v11
				if v7 != int32(204) {
					if v84&base.B2i32(v9 == int32(22)) == int32(0) {
						v124 = int32(8776401)
					} else {
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521408, 4, 4)))
						v124 = v111
					}
				} else {
					switch v9 - int32(19) {
					case 0:
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521364, 0, 4)))
						v124 = v91
					case 1:
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521380, 0, 4)))
						v124 = v93
					case 2:
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521396, 0, 4)))
						v124 = v95
					default:
						switch v9 - int32(168) {
						case 0:
							v112 = int32(18521312)
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4)))
							v124 = v115
						case 1:
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521332, 0, 4)))
							v124 = v119
						case 2:
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521348, 0, 4)))
							v124 = v117
						default:
							if v84&base.B2i32(v9 == int32(22)) == int32(0) {
								v124 = int32(8776401)
							} else {
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521408, 4, 4)))
								v124 = v111
							}
						}
					}
				}
			} else {
				v16 = v9 - int32(8)
				if base.Ui32(v16&int32(255)) < base.Ui32(int32(41)) {
					if base.I32_wrap_i64(int64(base.Ui64(int64(1759191768071))>>(uint(base.I64_extend_i32_u(v16))%64)))&int32(1) == int32(0) {
						v84 = v11
						if v7 != int32(204) {
							if v84&base.B2i32(v9 == int32(22)) == int32(0) {
								v124 = int32(8776401)
							} else {
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521408, 4, 4)))
								v124 = v111
							}
						} else {
							switch v9 - int32(19) {
							case 0:
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521364, 0, 4)))
								v124 = v91
							case 1:
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521380, 0, 4)))
								v124 = v93
							case 2:
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521396, 0, 4)))
								v124 = v95
							default:
								switch v9 - int32(168) {
								case 0:
									v112 = int32(18521312)
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4)))
									v124 = v115
								case 1:
									v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521332, 0, 4)))
									v124 = v119
								case 2:
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521348, 0, 4)))
									v124 = v117
								default:
									if v84&base.B2i32(v9 == int32(22)) == int32(0) {
										v124 = int32(8776401)
									} else {
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521408, 4, 4)))
										v124 = v111
									}
								}
							}
						}
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16&int32(255)<<(uint(int32(2))%32)+int32(18524236))), 0, 4)))
						v112 = v50
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4)))
						v124 = v115
					}
				} else {
					v84 = v11
					if v7 != int32(204) {
						if v84&base.B2i32(v9 == int32(22)) == int32(0) {
							v124 = int32(8776401)
						} else {
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521408, 4, 4)))
							v124 = v111
						}
					} else {
						switch v9 - int32(19) {
						case 0:
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521364, 0, 4)))
							v124 = v91
						case 1:
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521380, 0, 4)))
							v124 = v93
						case 2:
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521396, 0, 4)))
							v124 = v95
						default:
							switch v9 - int32(168) {
							case 0:
								v112 = int32(18521312)
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4)))
								v124 = v115
							case 1:
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521332, 0, 4)))
								v124 = v119
							case 2:
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521348, 0, 4)))
								v124 = v117
							default:
								if v84&base.B2i32(v9 == int32(22)) == int32(0) {
									v124 = int32(8776401)
								} else {
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521408, 4, 4)))
									v124 = v111
								}
							}
						}
					}
				}
			}
		}
		return v124
	}
}
func F_wolfSSL_get_cipher_name(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	if l0 == int32(0) {
		v8 = int32(0)
	} else {
		v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
		v7 = F_GetCipherNameInternal(m, v5, v6)
		mBase = m.M
		v8 = v7
	}
	return v8
}
