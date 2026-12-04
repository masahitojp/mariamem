package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_CIPHER_get_name(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
		v8 = int32(0)
		switch v6 {
		case 0:
			v48 = int32(1)
			switch v7 - int32(47) {
			case 0:
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523076, 0, 4)))
				v121 = v79
			case 1, 2, 3, 5, 7, 8, 9, 11, 12, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 57, 58, 59, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108:
				v81 = v48
				if v6 != int32(204) {
					if v81&base.B2i32(v7 == int32(22)) == int32(0) {
						v121 = int32(8776696)
					} else {
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
						v121 = v108
					}
				} else {
					switch v7 - int32(19) {
					case 0:
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
						v121 = v88
					case 1:
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
						v121 = v90
					case 2:
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
						v121 = v92
					default:
						switch v7 - int32(168) {
						case 0:
							v109 = int32(18523488)
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
							v121 = v112
						case 1:
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
							v121 = v116
						case 2:
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
							v121 = v114
						default:
							if v81&base.B2i32(v7 == int32(22)) == int32(0) {
								v121 = int32(8776696)
							} else {
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
								v121 = v108
							}
						}
					}
				}
			case 4:
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523108, 0, 4)))
				v121 = v75
			case 6:
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523092, 0, 4)))
				v121 = v77
			case 10:
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523124, 0, 4)))
				v121 = v73
			case 13:
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523236, 0, 4)))
				v121 = v71
			case 14:
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523252, 0, 4)))
				v121 = v69
			case 56:
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523268, 0, 4)))
				v121 = v67
			case 60:
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523284, 0, 4)))
				v121 = v65
			case 109:
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523300, 0, 4)))
				v121 = v63
			case 110:
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523316, 0, 4)))
				v121 = v61
			case 111:
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523332, 0, 4)))
				v121 = v59
			case 112:
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523348, 0, 4)))
				v121 = v57
			default:
				if v7 != int32(10) {
					v81 = v48
					if v6 != int32(204) {
						if v81&base.B2i32(v7 == int32(22)) == int32(0) {
							v121 = int32(8776696)
						} else {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
							v121 = v108
						}
					} else {
						switch v7 - int32(19) {
						case 0:
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
							v121 = v88
						case 1:
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
							v121 = v90
						case 2:
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
							v121 = v92
						default:
							switch v7 - int32(168) {
							case 0:
								v109 = int32(18523488)
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
								v121 = v112
							case 1:
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
								v121 = v116
							case 2:
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
								v121 = v114
							default:
								if v81&base.B2i32(v7 == int32(22)) == int32(0) {
									v121 = int32(8776696)
								} else {
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
									v121 = v108
								}
							}
						}
					}
				} else {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523056, 4, 4)))
					v121 = v55
				}
			}
		case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
			v81 = v8
			if v6 != int32(204) {
				if v81&base.B2i32(v7 == int32(22)) == int32(0) {
					v121 = int32(8776696)
				} else {
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
					v121 = v108
				}
			} else {
				switch v7 - int32(19) {
				case 0:
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
					v121 = v88
				case 1:
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
					v121 = v90
				case 2:
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
					v121 = v92
				default:
					switch v7 - int32(168) {
					case 0:
						v109 = int32(18523488)
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
						v121 = v112
					case 1:
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
						v121 = v116
					case 2:
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
						v121 = v114
					default:
						if v81&base.B2i32(v7 == int32(22)) == int32(0) {
							v121 = int32(8776696)
						} else {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
							v121 = v108
						}
					}
				}
			}
		case 19:
			v22 = (v7 - int32(1)) & int32(255)
			if base.Ui32(int32(3)) <= base.Ui32(v22) {
				v121 = int32(8776696)
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22<<(uint(int32(2))%32)+int32(18526400))), 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
				v121 = v32
			}
		default:
			if v6 != int32(192) {
				v81 = v8
				if v6 != int32(204) {
					if v81&base.B2i32(v7 == int32(22)) == int32(0) {
						v121 = int32(8776696)
					} else {
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
						v121 = v108
					}
				} else {
					switch v7 - int32(19) {
					case 0:
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
						v121 = v88
					case 1:
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
						v121 = v90
					case 2:
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
						v121 = v92
					default:
						switch v7 - int32(168) {
						case 0:
							v109 = int32(18523488)
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
							v121 = v112
						case 1:
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
							v121 = v116
						case 2:
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
							v121 = v114
						default:
							if v81&base.B2i32(v7 == int32(22)) == int32(0) {
								v121 = int32(8776696)
							} else {
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
								v121 = v108
							}
						}
					}
				}
			} else {
				v13 = v7 - int32(8)
				if base.Ui32(v13&int32(255)) < base.Ui32(int32(41)) {
					if base.I32_wrap_i64(int64(base.Ui64(int64(1759191768071))>>(uint(base.I64_extend_i32_u(v13))%64)))&int32(1) == int32(0) {
						v81 = v8
						if v6 != int32(204) {
							if v81&base.B2i32(v7 == int32(22)) == int32(0) {
								v121 = int32(8776696)
							} else {
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
								v121 = v108
							}
						} else {
							switch v7 - int32(19) {
							case 0:
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
								v121 = v88
							case 1:
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
								v121 = v90
							case 2:
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
								v121 = v92
							default:
								switch v7 - int32(168) {
								case 0:
									v109 = int32(18523488)
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
									v121 = v112
								case 1:
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
									v121 = v116
								case 2:
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
									v121 = v114
								default:
									if v81&base.B2i32(v7 == int32(22)) == int32(0) {
										v121 = int32(8776696)
									} else {
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
										v121 = v108
									}
								}
							}
						}
					} else {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13&int32(255)<<(uint(int32(2))%32)+int32(18526412))), 0, 4)))
						v109 = v47
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
						v121 = v112
					}
				} else {
					v81 = v8
					if v6 != int32(204) {
						if v81&base.B2i32(v7 == int32(22)) == int32(0) {
							v121 = int32(8776696)
						} else {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
							v121 = v108
						}
					} else {
						switch v7 - int32(19) {
						case 0:
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
							v121 = v88
						case 1:
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
							v121 = v90
						case 2:
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
							v121 = v92
						default:
							switch v7 - int32(168) {
							case 0:
								v109 = int32(18523488)
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
								v121 = v112
							case 1:
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
								v121 = v116
							case 2:
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
								v121 = v114
							default:
								if v81&base.B2i32(v7 == int32(22)) == int32(0) {
									v121 = int32(8776696)
								} else {
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
									v121 = v108
								}
							}
						}
					}
				}
			}
		}
		return v121
	}
}
func F_wolfSSL_CIPHER_get_version(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	v2 = int32(0)
	if l0 == v2 {
		v26 = v2
		return v26
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v5 == int32(0) {
			v26 = v2
			return v26
		} else {
			v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 494, 1))))
			if v8 != int32(3) {
				return int32(8544668)
			} else {
				v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 495, 1))))
				if base.Ui32(int32(4)) < base.Ui32(v14) {
					return int32(8544668)
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14<<(uint(int32(2))%32)+int32(18536404))), 0, 4)))
					v26 = v24
					return v26
				}
			}
		}
	}
}
func F_wolfSSL_get_cipher_name_iana(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
		v8 = int32(0)
		switch v6 {
		case 0:
			v48 = int32(1)
			switch v7 - int32(47) {
			case 0:
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523076, 0, 4)))
				v121 = v79
			case 1, 2, 3, 5, 7, 8, 9, 11, 12, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 57, 58, 59, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108:
				v81 = v48
				if v6 != int32(204) {
					if v81&base.B2i32(v7 == int32(22)) == int32(0) {
						v121 = int32(8776696)
					} else {
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
						v121 = v108
					}
				} else {
					switch v7 - int32(19) {
					case 0:
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
						v121 = v88
					case 1:
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
						v121 = v90
					case 2:
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
						v121 = v92
					default:
						switch v7 - int32(168) {
						case 0:
							v109 = int32(18523488)
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
							v121 = v112
						case 1:
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
							v121 = v116
						case 2:
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
							v121 = v114
						default:
							if v81&base.B2i32(v7 == int32(22)) == int32(0) {
								v121 = int32(8776696)
							} else {
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
								v121 = v108
							}
						}
					}
				}
			case 4:
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523108, 0, 4)))
				v121 = v75
			case 6:
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523092, 0, 4)))
				v121 = v77
			case 10:
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523124, 0, 4)))
				v121 = v73
			case 13:
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523236, 0, 4)))
				v121 = v71
			case 14:
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523252, 0, 4)))
				v121 = v69
			case 56:
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523268, 0, 4)))
				v121 = v67
			case 60:
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523284, 0, 4)))
				v121 = v65
			case 109:
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523300, 0, 4)))
				v121 = v63
			case 110:
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523316, 0, 4)))
				v121 = v61
			case 111:
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523332, 0, 4)))
				v121 = v59
			case 112:
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523348, 0, 4)))
				v121 = v57
			default:
				if v7 != int32(10) {
					v81 = v48
					if v6 != int32(204) {
						if v81&base.B2i32(v7 == int32(22)) == int32(0) {
							v121 = int32(8776696)
						} else {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
							v121 = v108
						}
					} else {
						switch v7 - int32(19) {
						case 0:
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
							v121 = v88
						case 1:
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
							v121 = v90
						case 2:
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
							v121 = v92
						default:
							switch v7 - int32(168) {
							case 0:
								v109 = int32(18523488)
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
								v121 = v112
							case 1:
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
								v121 = v116
							case 2:
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
								v121 = v114
							default:
								if v81&base.B2i32(v7 == int32(22)) == int32(0) {
									v121 = int32(8776696)
								} else {
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
									v121 = v108
								}
							}
						}
					}
				} else {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523056, 4, 4)))
					v121 = v55
				}
			}
		case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
			v81 = v8
			if v6 != int32(204) {
				if v81&base.B2i32(v7 == int32(22)) == int32(0) {
					v121 = int32(8776696)
				} else {
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
					v121 = v108
				}
			} else {
				switch v7 - int32(19) {
				case 0:
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
					v121 = v88
				case 1:
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
					v121 = v90
				case 2:
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
					v121 = v92
				default:
					switch v7 - int32(168) {
					case 0:
						v109 = int32(18523488)
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
						v121 = v112
					case 1:
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
						v121 = v116
					case 2:
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
						v121 = v114
					default:
						if v81&base.B2i32(v7 == int32(22)) == int32(0) {
							v121 = int32(8776696)
						} else {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
							v121 = v108
						}
					}
				}
			}
		case 19:
			v22 = (v7 - int32(1)) & int32(255)
			if base.Ui32(int32(3)) <= base.Ui32(v22) {
				v121 = int32(8776696)
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22<<(uint(int32(2))%32)+int32(18526400))), 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
				v121 = v32
			}
		default:
			if v6 != int32(192) {
				v81 = v8
				if v6 != int32(204) {
					if v81&base.B2i32(v7 == int32(22)) == int32(0) {
						v121 = int32(8776696)
					} else {
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
						v121 = v108
					}
				} else {
					switch v7 - int32(19) {
					case 0:
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
						v121 = v88
					case 1:
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
						v121 = v90
					case 2:
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
						v121 = v92
					default:
						switch v7 - int32(168) {
						case 0:
							v109 = int32(18523488)
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
							v121 = v112
						case 1:
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
							v121 = v116
						case 2:
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
							v121 = v114
						default:
							if v81&base.B2i32(v7 == int32(22)) == int32(0) {
								v121 = int32(8776696)
							} else {
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
								v121 = v108
							}
						}
					}
				}
			} else {
				v13 = v7 - int32(8)
				if base.Ui32(v13&int32(255)) < base.Ui32(int32(41)) {
					if base.I32_wrap_i64(int64(base.Ui64(int64(1759191768071))>>(uint(base.I64_extend_i32_u(v13))%64)))&int32(1) == int32(0) {
						v81 = v8
						if v6 != int32(204) {
							if v81&base.B2i32(v7 == int32(22)) == int32(0) {
								v121 = int32(8776696)
							} else {
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
								v121 = v108
							}
						} else {
							switch v7 - int32(19) {
							case 0:
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
								v121 = v88
							case 1:
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
								v121 = v90
							case 2:
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
								v121 = v92
							default:
								switch v7 - int32(168) {
								case 0:
									v109 = int32(18523488)
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
									v121 = v112
								case 1:
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
									v121 = v116
								case 2:
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
									v121 = v114
								default:
									if v81&base.B2i32(v7 == int32(22)) == int32(0) {
										v121 = int32(8776696)
									} else {
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
										v121 = v108
									}
								}
							}
						}
					} else {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13&int32(255)<<(uint(int32(2))%32)+int32(18526412))), 0, 4)))
						v109 = v47
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
						v121 = v112
					}
				} else {
					v81 = v8
					if v6 != int32(204) {
						if v81&base.B2i32(v7 == int32(22)) == int32(0) {
							v121 = int32(8776696)
						} else {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
							v121 = v108
						}
					} else {
						switch v7 - int32(19) {
						case 0:
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
							v121 = v88
						case 1:
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
							v121 = v90
						case 2:
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
							v121 = v92
						default:
							switch v7 - int32(168) {
							case 0:
								v109 = int32(18523488)
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
								v121 = v112
							case 1:
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
								v121 = v116
							case 2:
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
								v121 = v114
							default:
								if v81&base.B2i32(v7 == int32(22)) == int32(0) {
									v121 = int32(8776696)
								} else {
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
									v121 = v108
								}
							}
						}
					}
				}
			}
		}
		return v121
	}
}
