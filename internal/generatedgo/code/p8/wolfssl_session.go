package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_SESSION_CIPHER_get_name(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	if l0 == v2 {
		v72 = v2
	} else {
		if base.Ui32(l0) < base.Ui32(int32(18980256)) {
			v72 = l0
		} else {
			if base.Ui32(int32(18997856)) <= base.Ui32(l0) {
				v72 = l0
			} else {
				v17 = F_wc_LockMutex(m, int32(18980224))
				mBase = m.M
				if v17 != 0 {
					v72 = v2
				} else {
					v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
					if base.Ui32(int32(10)) < base.Ui32(v18) {
						v66 = v2
					} else {
						v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
						if base.Ui32(int32(2)) < base.Ui32(v21) {
							v66 = v2
						} else {
							v24 = base.AtomicFence(m)
							v26 = F_wc_LockMutex(m, int32(18972976))
							mBase = m.M
							if v26 != 0 {
								v66 = v2
							} else {
								v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
								v28 = base.AtomicFence(m)
								v35 = v18*int32(656) + int32(18973008) + v27*int32(216)
								v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 108, 1))))
								if v36 == int32(0) {
									v61 = v2
								} else {
									v44 = F_wc_Md5Hash(m, v35+int32(76), int32(32), v8)
									mBase = m.M
									if v44 != 0 {
										v61 = v2
									} else {
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
										v53 = int32(8)
										if v46 == int32(base.Ui32((v47^base.I32_rotr(v47, int32(16)))&int32(-16711936))>>(uint(v53)%32))^base.I32_rotr(v47, v53) {
											v59 = v35 + int32(8)
										} else {
											v59 = int32(0)
										}
										v61 = v59
									}
								}
								v64 = F_wc_UnLockMutex(m, int32(18972976))
								mBase = m.M
								v66 = v61
							}
						}
					}
					v70 = F_wc_UnLockMutex(m, int32(18980224))
					mBase = m.M
					v72 = v66
				}
			}
		}
	}
	m.G0 = v8 - int32(-64)
	if v72 == int32(0) {
		return int32(0)
	} else {
		v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 154, 1))))
		v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 155, 1))))
		v84 = int32(0)
		switch v82 {
		case 0:
			v124 = int32(1)
			switch v83 - int32(47) {
			case 0:
				v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523076, 0, 4)))
				v197 = v155
			case 1, 2, 3, 5, 7, 8, 9, 11, 12, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 57, 58, 59, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108:
				v157 = v124
				if v82 != int32(204) {
					if v157&base.B2i32(v83 == int32(22)) == int32(0) {
						v197 = int32(8776696)
					} else {
						v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
						v197 = v184
					}
				} else {
					switch v83 - int32(19) {
					case 0:
						v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
						v197 = v164
					case 1:
						v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
						v197 = v166
					case 2:
						v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
						v197 = v168
					default:
						switch v83 - int32(168) {
						case 0:
							v185 = int32(18523488)
							v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4)))
							v197 = v188
						case 1:
							v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
							v197 = v192
						case 2:
							v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
							v197 = v190
						default:
							if v157&base.B2i32(v83 == int32(22)) == int32(0) {
								v197 = int32(8776696)
							} else {
								v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
								v197 = v184
							}
						}
					}
				}
			case 4:
				v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523108, 0, 4)))
				v197 = v151
			case 6:
				v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523092, 0, 4)))
				v197 = v153
			case 10:
				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523124, 0, 4)))
				v197 = v149
			case 13:
				v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523236, 0, 4)))
				v197 = v147
			case 14:
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523252, 0, 4)))
				v197 = v145
			case 56:
				v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523268, 0, 4)))
				v197 = v143
			case 60:
				v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523284, 0, 4)))
				v197 = v141
			case 109:
				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523300, 0, 4)))
				v197 = v139
			case 110:
				v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523316, 0, 4)))
				v197 = v137
			case 111:
				v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523332, 0, 4)))
				v197 = v135
			case 112:
				v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523348, 0, 4)))
				v197 = v133
			default:
				if v83 != int32(10) {
					v157 = v124
					if v82 != int32(204) {
						if v157&base.B2i32(v83 == int32(22)) == int32(0) {
							v197 = int32(8776696)
						} else {
							v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
							v197 = v184
						}
					} else {
						switch v83 - int32(19) {
						case 0:
							v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
							v197 = v164
						case 1:
							v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
							v197 = v166
						case 2:
							v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
							v197 = v168
						default:
							switch v83 - int32(168) {
							case 0:
								v185 = int32(18523488)
								v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4)))
								v197 = v188
							case 1:
								v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
								v197 = v192
							case 2:
								v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
								v197 = v190
							default:
								if v157&base.B2i32(v83 == int32(22)) == int32(0) {
									v197 = int32(8776696)
								} else {
									v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
									v197 = v184
								}
							}
						}
					}
				} else {
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523056, 4, 4)))
					v197 = v131
				}
			}
		case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
			v157 = v84
			if v82 != int32(204) {
				if v157&base.B2i32(v83 == int32(22)) == int32(0) {
					v197 = int32(8776696)
				} else {
					v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
					v197 = v184
				}
			} else {
				switch v83 - int32(19) {
				case 0:
					v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
					v197 = v164
				case 1:
					v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
					v197 = v166
				case 2:
					v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
					v197 = v168
				default:
					switch v83 - int32(168) {
					case 0:
						v185 = int32(18523488)
						v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4)))
						v197 = v188
					case 1:
						v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
						v197 = v192
					case 2:
						v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
						v197 = v190
					default:
						if v157&base.B2i32(v83 == int32(22)) == int32(0) {
							v197 = int32(8776696)
						} else {
							v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
							v197 = v184
						}
					}
				}
			}
		case 19:
			v98 = (v83 - int32(1)) & int32(255)
			if base.Ui32(int32(3)) <= base.Ui32(v98) {
				v197 = int32(8776696)
			} else {
				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98<<(uint(int32(2))%32)+int32(18526400))), 0, 4)))
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
				v197 = v108
			}
		default:
			if v82 != int32(192) {
				v157 = v84
				if v82 != int32(204) {
					if v157&base.B2i32(v83 == int32(22)) == int32(0) {
						v197 = int32(8776696)
					} else {
						v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
						v197 = v184
					}
				} else {
					switch v83 - int32(19) {
					case 0:
						v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
						v197 = v164
					case 1:
						v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
						v197 = v166
					case 2:
						v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
						v197 = v168
					default:
						switch v83 - int32(168) {
						case 0:
							v185 = int32(18523488)
							v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4)))
							v197 = v188
						case 1:
							v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
							v197 = v192
						case 2:
							v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
							v197 = v190
						default:
							if v157&base.B2i32(v83 == int32(22)) == int32(0) {
								v197 = int32(8776696)
							} else {
								v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
								v197 = v184
							}
						}
					}
				}
			} else {
				v89 = v83 - int32(8)
				if base.Ui32(v89&int32(255)) < base.Ui32(int32(41)) {
					if base.I32_wrap_i64(int64(base.Ui64(int64(1759191768071))>>(uint(base.I64_extend_i32_u(v89))%64)))&int32(1) == int32(0) {
						v157 = v84
						if v82 != int32(204) {
							if v157&base.B2i32(v83 == int32(22)) == int32(0) {
								v197 = int32(8776696)
							} else {
								v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
								v197 = v184
							}
						} else {
							switch v83 - int32(19) {
							case 0:
								v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
								v197 = v164
							case 1:
								v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
								v197 = v166
							case 2:
								v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
								v197 = v168
							default:
								switch v83 - int32(168) {
								case 0:
									v185 = int32(18523488)
									v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4)))
									v197 = v188
								case 1:
									v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
									v197 = v192
								case 2:
									v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
									v197 = v190
								default:
									if v157&base.B2i32(v83 == int32(22)) == int32(0) {
										v197 = int32(8776696)
									} else {
										v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
										v197 = v184
									}
								}
							}
						}
					} else {
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89&int32(255)<<(uint(int32(2))%32)+int32(18526412))), 0, 4)))
						v185 = v123
						v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4)))
						v197 = v188
					}
				} else {
					v157 = v84
					if v82 != int32(204) {
						if v157&base.B2i32(v83 == int32(22)) == int32(0) {
							v197 = int32(8776696)
						} else {
							v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
							v197 = v184
						}
					} else {
						switch v83 - int32(19) {
						case 0:
							v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523540, 0, 4)))
							v197 = v164
						case 1:
							v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523556, 0, 4)))
							v197 = v166
						case 2:
							v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523572, 0, 4)))
							v197 = v168
						default:
							switch v83 - int32(168) {
							case 0:
								v185 = int32(18523488)
								v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4)))
								v197 = v188
							case 1:
								v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523508, 0, 4)))
								v197 = v192
							case 2:
								v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523524, 0, 4)))
								v197 = v190
							default:
								if v157&base.B2i32(v83 == int32(22)) == int32(0) {
									v197 = int32(8776696)
								} else {
									v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18523584, 4, 4)))
									v197 = v184
								}
							}
						}
					}
				}
			}
		}
		return v197
	}
}
func F_wolfSSL_SESSION_get_ticket_lifetime_hint(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v82 int32
	_ = v82
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	if l0 == v2 {
		v72 = v2
	} else {
		if base.Ui32(l0) < base.Ui32(int32(18980256)) {
			v72 = l0
		} else {
			if base.Ui32(int32(18997856)) <= base.Ui32(l0) {
				v72 = l0
			} else {
				v17 = F_wc_LockMutex(m, int32(18980224))
				mBase = m.M
				if v17 != 0 {
					v72 = v2
				} else {
					v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
					if base.Ui32(int32(10)) < base.Ui32(v18) {
						v66 = v2
					} else {
						v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
						if base.Ui32(int32(2)) < base.Ui32(v21) {
							v66 = v2
						} else {
							v24 = base.AtomicFence(m)
							v26 = F_wc_LockMutex(m, int32(18972976))
							mBase = m.M
							if v26 != 0 {
								v66 = v2
							} else {
								v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
								v28 = base.AtomicFence(m)
								v35 = v18*int32(656) + int32(18973008) + v27*int32(216)
								v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 108, 1))))
								if v36 == int32(0) {
									v61 = v2
								} else {
									v44 = F_wc_Md5Hash(m, v35+int32(76), int32(32), v8)
									mBase = m.M
									if v44 != 0 {
										v61 = v2
									} else {
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
										v53 = int32(8)
										if v46 == int32(base.Ui32((v47^base.I32_rotr(v47, int32(16)))&int32(-16711936))>>(uint(v53)%32))^base.I32_rotr(v47, v53) {
											v59 = v35 + int32(8)
										} else {
											v59 = int32(0)
										}
										v61 = v59
									}
								}
								v64 = F_wc_UnLockMutex(m, int32(18972976))
								mBase = m.M
								v66 = v61
							}
						}
					}
					v70 = F_wc_UnLockMutex(m, int32(18980224))
					mBase = m.M
					v72 = v66
				}
			}
		}
	}
	m.G0 = v8 - int32(-64)
	if v72 == int32(0) {
		return int32(0)
	} else {
		v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 64, 4)))
		return v82
	}
}
func F_wolfSSL_SESSION_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	v3 = F_wolfSSL_Malloc(m, int32(216))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			v7 = int32(0)
			base.MemoryFill(m, v3, v7, int32(216))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(8))), 0, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 52, 4))) = v7
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 8))) = int64(-4294967293)
		} else {
		}
		return v3
	}
}
