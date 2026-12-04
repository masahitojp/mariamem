package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_EC_GROUP_new_by_curve_name(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v62 int32
	_ = v62
	v4 = F_wolfSSL_Malloc(m, int32(12))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v4 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8))) = int64(0)
	v16 = l0 - int32(1)
	if base.Ui32(v16) <= base.Ui32(int32(26)) {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	goto L5
L5:
	;
	return v4
L6:
	;
	goto L5
L7:
	;
	goto L6
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18537440, 0, 4)))
	if v35 == int32(0) {
		goto L7
	} else {
		goto L13
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(-1)
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16<<(uint(int32(1))%32)+int32(15930360))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v25
	v33 = l0
	goto L8
L10:
	;
	goto L11
L11:
	;
	v27 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = l0
	v30 = F_NIDToEccEnum(m, l0)
	mBase = m.M
	if v30 == v27 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v33 = v30
	goto L8
L13:
	;
	v41 = int32(44)
	v42 = int32(0)
	goto L14
L14:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(18537400))), 0, 4)))
	if v33 == v47 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L7
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = v42
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(18537440))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4))) = v52
	goto L6
L17:
	;
	goto L18
L18:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(18537448))), 0, 4)))
	if v62 != 0 {
		v41 = v41 + int32(52)
		v42 = v42 + int32(1)
		goto L14
	} else {
		goto L19
	}
L19:
	;
	goto L15
}
func F_wolfSSL_EC_GROUP_order_bits(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	v4 = m.G0
	v6 = v4 - int32(2064)
	m.G0 = v6
	v8 = int32(-1)
	if l0 == int32(0) {
		v116 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v6 + int32(2064)
	v120 = int32(0)
	if v120 < v116 {
		goto L40
	} else {
		goto L41
	}
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v11 < int32(0) {
		v116 = v8
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if v6 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v26 != 0 {
		v116 = v26
		goto L1
	} else {
		goto L8
	}
L5:
	;
	v26 = int32(-98)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v17 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v17)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v17
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 1))) = uint8(v17)
	v23 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2, 2))) = uint16(v23)
	v26 = v17
	goto L4
L8:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27*int32(52)+int32(18537440))), 24, 4)))
	v34 = F_sp_read_radix(m, v6, v32, int32(16))
	mBase = m.M
	if v34 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	if v6 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v95 = v34
	goto L11
L11:
	;
	if v6 != 0 {
		goto L34
	} else {
		goto L35
	}
L12:
	;
	v95 = v94
	goto L11
L13:
	;
	v94 = int32(0)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if v43 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v94 = int32(0)
	goto L12
L17:
	;
	goto L18
L18:
	;
	v56 = v43<<(uint(int32(2))%32) + v6 + int32(4)
	v58 = v43 << (uint(int32(5)) % 32)
	v59 = v43 + int32(1)
	goto L20
L19:
	;
	if base.Ui32(v60) <= base.Ui32(int32(65535)) {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	if v60 != 0 {
		goto L19
	} else {
		goto L22
	}
L21:
	;
	v94 = int32(0)
	goto L12
L22:
	;
	v66 = v59 - int32(1)
	if int32(2) <= v66 {
		v56 = v56 - int32(4)
		v58 = v58 - int32(32)
		v59 = v66
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v94 = v58 - base.I32_clz(v60)
	goto L12
L25:
	;
	goto L26
L26:
	;
	if int32(0) <= v60 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v77 = v60
	v78 = v58
	goto L30
L28:
	;
	v88 = v58
	goto L29
L29:
	;
	v94 = v88
	goto L12
L30:
	;
	v80 = int32(1)
	v81 = v78 - v80
	v83 = v77 << (uint(v80) % 32)
	if int32(0) <= v83 {
		v77 = v83
		v78 = v81
		goto L30
	} else {
		goto L32
	}
L31:
	;
	v88 = v81
	goto L29
L32:
	;
	goto L31
L33:
	;
	v116 = v95
	goto L1
L34:
	;
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if v97 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	v109 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v109)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v109
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 1))) = uint8(v109)
	goto L36
L38:
	;
	v101 = v97 << (uint(int32(2)) % 32)
	if v101 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	base.MemoryFill(m, v6+int32(8), int32(0), v101)
	goto L37
L40:
	;
	v123 = v116
	goto L42
L41:
	;
	v123 = v120
	goto L42
L42:
	;
	return v123
}
func F_wolfSSL_EC_KEY_generate_key(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	v2 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l0 == v2 {
		v122 = v2
		m.G0 = v9 + int32(16)
		return v122
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v13 == int32(0) {
			v122 = v2
			m.G0 = v9 + int32(16)
			return v122
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v16 == int32(0) {
				v122 = v2
				m.G0 = v9 + int32(16)
				return v122
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				if v19 < int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(0)
				} else {
				}
				v24 = F_wc_InitRng(m, v9)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					if v24 == int32(0) {
						v62 = v9
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
						if v64 != 0 {
							switch v64 - int32(704) {
							case 0:
								v102 = int32(8)
							case 1:
								v102 = int32(9)
							case 2:
								v102 = int32(10)
							case 3:
								v102 = int32(11)
							case 4:
								v102 = int32(17)
							case 5:
								v102 = int32(12)
							case 6:
								v102 = int32(13)
							case 7:
								v102 = int32(18)
							case 8:
								v102 = int32(19)
							case 9:
								v102 = int32(14)
							case 10:
								v102 = int32(20)
							case 11:
								v102 = int32(15)
							case 12:
								v102 = int32(16)
							default:
								switch v64 - int32(409) {
								case 0:
									v100 = int32(1)
									v102 = v100
								case 1:
									v102 = int32(2)
								case 2:
									v102 = int32(3)
								case 3:
									v102 = int32(4)
								case 4:
									v102 = int32(5)
								case 5, 7, 8:
									v100 = int32(-1)
									v102 = v100
								case 6:
									v102 = int32(7)
								case 9:
									v102 = int32(6)
								default:
									switch v64 - int32(921) {
									case 0:
										v102 = int32(21)
									default:
										v100 = int32(-1)
										v102 = v100
									case 2:
										v102 = int32(22)
									case 4:
										v102 = int32(23)
									case 6:
										v102 = int32(24)
									case 8:
										v102 = int32(25)
									case 10:
										v102 = int32(26)
									case 12:
										v102 = int32(27)
									}
								}
							}
							v103 = v102
						} else {
							v103 = v2
						}
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v106 = F_wc_ecc_make_key_ex(m, v62, int32(0), v105, v103)
						mBase = m.M
						v107 = m.ExcPending
						if v107 != 0 {
							return int32(0)
						} else {
							if v24 == int32(0) {
								v110 = F_wc_FreeRng(m, v62)
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									return int32(0)
								} else {
									if v106 == int32(0) {
										v118 = F_SetECKeyExternal(m, l0)
										mBase = m.M
										v119 = m.ExcPending
										if v119 != 0 {
											return int32(0)
										} else {
											v122 = base.B2i32(v118 == int32(1))
											m.G0 = v9 + int32(16)
											return v122
										}
									} else {
										v122 = int32(0)
										m.G0 = v9 + int32(16)
										return v122
									}
								}
							} else {
								if v106 == int32(0) {
									v118 = F_SetECKeyExternal(m, l0)
									mBase = m.M
									v119 = m.ExcPending
									if v119 != 0 {
										return int32(0)
									} else {
										v122 = base.B2i32(v118 == int32(1))
										m.G0 = v9 + int32(16)
										return v122
									}
								} else {
									v122 = int32(0)
									m.G0 = v9 + int32(16)
									return v122
								}
							}
						}
					} else {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
						if v34 != 0 {
							v62 = int32(18997860)
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
							if v64 != 0 {
								switch v64 - int32(704) {
								case 0:
									v102 = int32(8)
								case 1:
									v102 = int32(9)
								case 2:
									v102 = int32(10)
								case 3:
									v102 = int32(11)
								case 4:
									v102 = int32(17)
								case 5:
									v102 = int32(12)
								case 6:
									v102 = int32(13)
								case 7:
									v102 = int32(18)
								case 8:
									v102 = int32(19)
								case 9:
									v102 = int32(14)
								case 10:
									v102 = int32(20)
								case 11:
									v102 = int32(15)
								case 12:
									v102 = int32(16)
								default:
									switch v64 - int32(409) {
									case 0:
										v100 = int32(1)
										v102 = v100
									case 1:
										v102 = int32(2)
									case 2:
										v102 = int32(3)
									case 3:
										v102 = int32(4)
									case 4:
										v102 = int32(5)
									case 5, 7, 8:
										v100 = int32(-1)
										v102 = v100
									case 6:
										v102 = int32(7)
									case 9:
										v102 = int32(6)
									default:
										switch v64 - int32(921) {
										case 0:
											v102 = int32(21)
										default:
											v100 = int32(-1)
											v102 = v100
										case 2:
											v102 = int32(22)
										case 4:
											v102 = int32(23)
										case 6:
											v102 = int32(24)
										case 8:
											v102 = int32(25)
										case 10:
											v102 = int32(26)
										case 12:
											v102 = int32(27)
										}
									}
								}
								v103 = v102
							} else {
								v103 = v2
							}
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v106 = F_wc_ecc_make_key_ex(m, v62, int32(0), v105, v103)
							mBase = m.M
							v107 = m.ExcPending
							if v107 != 0 {
								return int32(0)
							} else {
								if v24 == int32(0) {
									v110 = F_wc_FreeRng(m, v62)
									mBase = m.M
									v111 = m.ExcPending
									if v111 != 0 {
										return int32(0)
									} else {
										if v106 == int32(0) {
											v118 = F_SetECKeyExternal(m, l0)
											mBase = m.M
											v119 = m.ExcPending
											if v119 != 0 {
												return int32(0)
											} else {
												v122 = base.B2i32(v118 == int32(1))
												m.G0 = v9 + int32(16)
												return v122
											}
										} else {
											v122 = int32(0)
											m.G0 = v9 + int32(16)
											return v122
										}
									}
								} else {
									if v106 == int32(0) {
										v118 = F_SetECKeyExternal(m, l0)
										mBase = m.M
										v119 = m.ExcPending
										if v119 != 0 {
											return int32(0)
										} else {
											v122 = base.B2i32(v118 == int32(1))
											m.G0 = v9 + int32(16)
											return v122
										}
									} else {
										v122 = int32(0)
										m.G0 = v9 + int32(16)
										return v122
									}
								}
							}
						} else {
							v38 = F___pthread_mutex_lock(m, int32(18998020))
							mBase = m.M
							if v38 != 0 {
								v39 = int32(-106)
							} else {
								v39 = int32(0)
							}
							if v39 == int32(0) {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
								if v43 != 0 {
									v53 = F___pthread_mutex_unlock(m, int32(18998020))
									mBase = m.M
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
									if v56 == int32(0) {
										v122 = v2
										m.G0 = v9 + int32(16)
										return v122
									} else {
										v62 = int32(18997860)
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
										if v64 != 0 {
											switch v64 - int32(704) {
											case 0:
												v102 = int32(8)
											case 1:
												v102 = int32(9)
											case 2:
												v102 = int32(10)
											case 3:
												v102 = int32(11)
											case 4:
												v102 = int32(17)
											case 5:
												v102 = int32(12)
											case 6:
												v102 = int32(13)
											case 7:
												v102 = int32(18)
											case 8:
												v102 = int32(19)
											case 9:
												v102 = int32(14)
											case 10:
												v102 = int32(20)
											case 11:
												v102 = int32(15)
											case 12:
												v102 = int32(16)
											default:
												switch v64 - int32(409) {
												case 0:
													v100 = int32(1)
													v102 = v100
												case 1:
													v102 = int32(2)
												case 2:
													v102 = int32(3)
												case 3:
													v102 = int32(4)
												case 4:
													v102 = int32(5)
												case 5, 7, 8:
													v100 = int32(-1)
													v102 = v100
												case 6:
													v102 = int32(7)
												case 9:
													v102 = int32(6)
												default:
													switch v64 - int32(921) {
													case 0:
														v102 = int32(21)
													default:
														v100 = int32(-1)
														v102 = v100
													case 2:
														v102 = int32(22)
													case 4:
														v102 = int32(23)
													case 6:
														v102 = int32(24)
													case 8:
														v102 = int32(25)
													case 10:
														v102 = int32(26)
													case 12:
														v102 = int32(27)
													}
												}
											}
											v103 = v102
										} else {
											v103 = v2
										}
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										v106 = F_wc_ecc_make_key_ex(m, v62, int32(0), v105, v103)
										mBase = m.M
										v107 = m.ExcPending
										if v107 != 0 {
											return int32(0)
										} else {
											if v24 == int32(0) {
												v110 = F_wc_FreeRng(m, v62)
												mBase = m.M
												v111 = m.ExcPending
												if v111 != 0 {
													return int32(0)
												} else {
													if v106 == int32(0) {
														v118 = F_SetECKeyExternal(m, l0)
														mBase = m.M
														v119 = m.ExcPending
														if v119 != 0 {
															return int32(0)
														} else {
															v122 = base.B2i32(v118 == int32(1))
															m.G0 = v9 + int32(16)
															return v122
														}
													} else {
														v122 = int32(0)
														m.G0 = v9 + int32(16)
														return v122
													}
												}
											} else {
												if v106 == int32(0) {
													v118 = F_SetECKeyExternal(m, l0)
													mBase = m.M
													v119 = m.ExcPending
													if v119 != 0 {
														return int32(0)
													} else {
														v122 = base.B2i32(v118 == int32(1))
														m.G0 = v9 + int32(16)
														return v122
													}
												} else {
													v122 = int32(0)
													m.G0 = v9 + int32(16)
													return v122
												}
											}
										}
									}
								} else {
									v45 = F_wc_InitRng(m, int32(18997860))
									mBase = m.M
									v46 = m.ExcPending
									if v46 != 0 {
										return int32(0)
									} else {
										if v45 != 0 {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4))) = int32(1)
										}
										v53 = F___pthread_mutex_unlock(m, int32(18998020))
										mBase = m.M
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
										if v56 == int32(0) {
											v122 = v2
											m.G0 = v9 + int32(16)
											return v122
										} else {
											v62 = int32(18997860)
											v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
											if v64 != 0 {
												switch v64 - int32(704) {
												case 0:
													v102 = int32(8)
												case 1:
													v102 = int32(9)
												case 2:
													v102 = int32(10)
												case 3:
													v102 = int32(11)
												case 4:
													v102 = int32(17)
												case 5:
													v102 = int32(12)
												case 6:
													v102 = int32(13)
												case 7:
													v102 = int32(18)
												case 8:
													v102 = int32(19)
												case 9:
													v102 = int32(14)
												case 10:
													v102 = int32(20)
												case 11:
													v102 = int32(15)
												case 12:
													v102 = int32(16)
												default:
													switch v64 - int32(409) {
													case 0:
														v100 = int32(1)
														v102 = v100
													case 1:
														v102 = int32(2)
													case 2:
														v102 = int32(3)
													case 3:
														v102 = int32(4)
													case 4:
														v102 = int32(5)
													case 5, 7, 8:
														v100 = int32(-1)
														v102 = v100
													case 6:
														v102 = int32(7)
													case 9:
														v102 = int32(6)
													default:
														switch v64 - int32(921) {
														case 0:
															v102 = int32(21)
														default:
															v100 = int32(-1)
															v102 = v100
														case 2:
															v102 = int32(22)
														case 4:
															v102 = int32(23)
														case 6:
															v102 = int32(24)
														case 8:
															v102 = int32(25)
														case 10:
															v102 = int32(26)
														case 12:
															v102 = int32(27)
														}
													}
												}
												v103 = v102
											} else {
												v103 = v2
											}
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											v106 = F_wc_ecc_make_key_ex(m, v62, int32(0), v105, v103)
											mBase = m.M
											v107 = m.ExcPending
											if v107 != 0 {
												return int32(0)
											} else {
												if v24 == int32(0) {
													v110 = F_wc_FreeRng(m, v62)
													mBase = m.M
													v111 = m.ExcPending
													if v111 != 0 {
														return int32(0)
													} else {
														if v106 == int32(0) {
															v118 = F_SetECKeyExternal(m, l0)
															mBase = m.M
															v119 = m.ExcPending
															if v119 != 0 {
																return int32(0)
															} else {
																v122 = base.B2i32(v118 == int32(1))
																m.G0 = v9 + int32(16)
																return v122
															}
														} else {
															v122 = int32(0)
															m.G0 = v9 + int32(16)
															return v122
														}
													}
												} else {
													if v106 == int32(0) {
														v118 = F_SetECKeyExternal(m, l0)
														mBase = m.M
														v119 = m.ExcPending
														if v119 != 0 {
															return int32(0)
														} else {
															v122 = base.B2i32(v118 == int32(1))
															m.G0 = v9 + int32(16)
															return v122
														}
													} else {
														v122 = int32(0)
														m.G0 = v9 + int32(16)
														return v122
													}
												}
											}
										}
									}
								}
							} else {
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
								if v56 == int32(0) {
									v122 = v2
									m.G0 = v9 + int32(16)
									return v122
								} else {
									v62 = int32(18997860)
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
									if v64 != 0 {
										switch v64 - int32(704) {
										case 0:
											v102 = int32(8)
										case 1:
											v102 = int32(9)
										case 2:
											v102 = int32(10)
										case 3:
											v102 = int32(11)
										case 4:
											v102 = int32(17)
										case 5:
											v102 = int32(12)
										case 6:
											v102 = int32(13)
										case 7:
											v102 = int32(18)
										case 8:
											v102 = int32(19)
										case 9:
											v102 = int32(14)
										case 10:
											v102 = int32(20)
										case 11:
											v102 = int32(15)
										case 12:
											v102 = int32(16)
										default:
											switch v64 - int32(409) {
											case 0:
												v100 = int32(1)
												v102 = v100
											case 1:
												v102 = int32(2)
											case 2:
												v102 = int32(3)
											case 3:
												v102 = int32(4)
											case 4:
												v102 = int32(5)
											case 5, 7, 8:
												v100 = int32(-1)
												v102 = v100
											case 6:
												v102 = int32(7)
											case 9:
												v102 = int32(6)
											default:
												switch v64 - int32(921) {
												case 0:
													v102 = int32(21)
												default:
													v100 = int32(-1)
													v102 = v100
												case 2:
													v102 = int32(22)
												case 4:
													v102 = int32(23)
												case 6:
													v102 = int32(24)
												case 8:
													v102 = int32(25)
												case 10:
													v102 = int32(26)
												case 12:
													v102 = int32(27)
												}
											}
										}
										v103 = v102
									} else {
										v103 = v2
									}
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									v106 = F_wc_ecc_make_key_ex(m, v62, int32(0), v105, v103)
									mBase = m.M
									v107 = m.ExcPending
									if v107 != 0 {
										return int32(0)
									} else {
										if v24 == int32(0) {
											v110 = F_wc_FreeRng(m, v62)
											mBase = m.M
											v111 = m.ExcPending
											if v111 != 0 {
												return int32(0)
											} else {
												if v106 == int32(0) {
													v118 = F_SetECKeyExternal(m, l0)
													mBase = m.M
													v119 = m.ExcPending
													if v119 != 0 {
														return int32(0)
													} else {
														v122 = base.B2i32(v118 == int32(1))
														m.G0 = v9 + int32(16)
														return v122
													}
												} else {
													v122 = int32(0)
													m.G0 = v9 + int32(16)
													return v122
												}
											}
										} else {
											if v106 == int32(0) {
												v118 = F_SetECKeyExternal(m, l0)
												mBase = m.M
												v119 = m.ExcPending
												if v119 != 0 {
													return int32(0)
												} else {
													v122 = base.B2i32(v118 == int32(1))
													m.G0 = v9 + int32(16)
													return v122
												}
											} else {
												v122 = int32(0)
												m.G0 = v9 + int32(16)
												return v122
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_EC_KEY_up_ref(m *base.Module, l0 int32) int32 {
	var v6 int32
	_ = v6
	if l0 != 0 {
		v6 = base.AtomicRmwAdd32(m, l0+int32(28), int32(0), int32(1))
	} else {
	}
	return base.B2i32(l0 != int32(0))
}
func F_wolfSSL_EC_POINT_cmp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	v5 = int32(-1)
	if l0 == int32(0) {
		v40 = v5
	} else {
		if l1 == int32(0) {
			v40 = v5
		} else {
			if l2 == int32(0) {
				v40 = v5
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				if v12 == int32(0) {
					v40 = v5
				} else {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
					if v15 == int32(0) {
						v40 = v5
					} else {
						v19 = int32(-173)
						if v12 == int32(0) {
							v35 = v19
						} else {
							if v15 == int32(0) {
								v35 = v19
							} else {
								v24 = F_sp_cmp(m, v12, v15)
								mBase = m.M
								if v24 != 0 {
									v35 = v24
								} else {
									v25 = int32(2060)
									v29 = F_sp_cmp(m, v12+v25, v15+v25)
									mBase = m.M
									if v29 != 0 {
										v35 = v29
									} else {
										v30 = int32(4120)
										v34 = F_sp_cmp(m, v12+v30, v15+v30)
										mBase = m.M
										v35 = v34
									}
								}
							}
						}
						v40 = base.B2i32(v35 != int32(0))
					}
				}
			}
		}
	}
	return v40
}
func F_wolfSSL_EC_POINT_mul(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v262, v262__h uint64
	_, _ = v262, v262__h
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v281 int32
	_ = v281
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v490 int32
	_ = v490
	var v498 int32
	_ = v498
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v518 int32
	_ = v518
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v535 int32
	_ = v535
	var v545 int32
	_ = v545
	v7 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(4128)
	m.G0 = v12
	v18 = base.B2i32(l0 != v7) & base.B2i32(l1 != v7)
	if v18 == v7 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v12 + int32(4128)
	return v545
L2:
	;
	v535 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v535)
	v545 = v535
	goto L1
L3:
	;
	v175 = int32(0)
	if l2 != 0 {
		goto L74
	} else {
		goto L75
	}
L4:
	;
	v171 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v171)
	goto L3
L5:
	;
	if v18 != 0 {
		goto L3
	} else {
		goto L72
	}
L6:
	;
	if l3 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))))
	if v23 != 0 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if v24 == int32(0) {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v27 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v167 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v167)
	goto L2
L11:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	if v28 == int32(0) {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v71 != 0 {
		goto L32
	} else {
		goto L33
	}
L14:
	;
	v31 = int32(0)
	v40 = base.B2i32(v28 == v31) | base.B2i32(v24 == v31)
	if v40 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v68 != 0 {
		goto L10
	} else {
		goto L31
	}
L16:
	;
	v41 = int32(-98)
	goto L18
L17:
	;
	v41 = v31
	goto L18
L18:
	;
	v43 = base.B2i32(v28 == v24)
	if v28 == v24 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v44 = v41
	goto L21
L20:
	;
	v44 = int32(-98)
	goto L21
L21:
	;
	if v28 == v24 {
		v68 = v44
		goto L22
	} else {
		goto L23
	}
L22:
	;
	goto L15
L23:
	;
	if v40 != 0 {
		v68 = v44
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 2))))
	v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))))
	if base.Ui32(v47) < base.Ui32(v46) {
		v68 = int32(-98)
		goto L22
	} else {
		goto L25
	}
L25:
	;
	if v46 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v63)
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 1))) = uint8(v65)
	v68 = int32(0)
	goto L22
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = int32(0)
	goto L26
L28:
	;
	goto L29
L29:
	;
	v54 = v46 << (uint(int32(2)) % 32)
	if v54 == int32(0) {
		goto L26
	} else {
		goto L30
	}
L30:
	;
	v57 = int32(8)
	base.MemoryCopy(m, v24+v57, v28+v57, v54)
	goto L26
L31:
	;
	goto L13
L32:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	if v72 == int32(0) {
		goto L10
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v117 == int32(0) {
		goto L4
	} else {
		goto L53
	}
L35:
	;
	v76 = v24 + int32(2060)
	v77 = int32(0)
	v86 = base.B2i32(v72 == v77) | base.B2i32(v76 == v77)
	if v86 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if v114 != 0 {
		goto L10
	} else {
		goto L52
	}
L37:
	;
	v87 = int32(-98)
	goto L39
L38:
	;
	v87 = v77
	goto L39
L39:
	;
	v89 = base.B2i32(v72 == v76)
	if v72 == v76 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v90 = v87
	goto L42
L41:
	;
	v90 = int32(-98)
	goto L42
L42:
	;
	if v72 == v76 {
		v114 = v90
		goto L43
	} else {
		goto L44
	}
L43:
	;
	goto L36
L44:
	;
	if v86 != 0 {
		v114 = v90
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 2))))
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 2, 2))))
	if base.Ui32(v93) < base.Ui32(v92) {
		v114 = int32(-98)
		goto L43
	} else {
		goto L46
	}
L46:
	;
	if v92 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 2))) = uint16(v109)
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 1))) = uint8(v111)
	v114 = int32(0)
	goto L43
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4))) = int32(0)
	goto L47
L49:
	;
	goto L50
L50:
	;
	v100 = v92 << (uint(int32(2)) % 32)
	if v100 == int32(0) {
		goto L47
	} else {
		goto L51
	}
L51:
	;
	base.MemoryCopy(m, v24+int32(2068), v72+int32(8), v100)
	goto L47
L52:
	;
	goto L34
L53:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	if v120 == int32(0) {
		goto L10
	} else {
		goto L54
	}
L54:
	;
	v124 = v24 + int32(4120)
	v125 = int32(0)
	v134 = base.B2i32(v120 == v125) | base.B2i32(v124 == v125)
	if v134 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v162 == int32(0) {
		goto L4
	} else {
		goto L71
	}
L56:
	;
	v135 = int32(-98)
	goto L58
L57:
	;
	v135 = v125
	goto L58
L58:
	;
	v137 = base.B2i32(v120 == v124)
	if v120 == v124 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v138 = v135
	goto L61
L60:
	;
	v138 = int32(-98)
	goto L61
L61:
	;
	if v120 == v124 {
		v162 = v138
		goto L62
	} else {
		goto L63
	}
L62:
	;
	goto L55
L63:
	;
	if v134 != 0 {
		v162 = v138
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 2, 2))))
	if base.Ui32(v141) < base.Ui32(v140) {
		v162 = int32(-98)
		goto L62
	} else {
		goto L65
	}
L65:
	;
	if v140 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 2))) = uint16(v157)
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 1))) = uint8(v159)
	v162 = int32(0)
	goto L62
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4))) = int32(0)
	goto L66
L68:
	;
	goto L69
L69:
	;
	v148 = v140 << (uint(int32(2)) % 32)
	if v148 == int32(0) {
		goto L66
	} else {
		goto L70
	}
L70:
	;
	base.MemoryCopy(m, v24+int32(4128), v120+int32(8), v148)
	goto L66
L71:
	;
	goto L10
L72:
	;
	if l1 != 0 {
		goto L2
	} else {
		goto L73
	}
L73:
	;
	v545 = int32(0)
	goto L1
L74:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v178 = v177
	goto L76
L75:
	;
	v178 = v175
	goto L76
L76:
	;
	if l3 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v180 = v179
	goto L79
L78:
	;
	v180 = v175
	goto L79
L79:
	;
	v181 = int32(0)
	if l4 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v184 = v183
	goto L82
L81:
	;
	v184 = v181
	goto L82
L82:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v188 = v12 + int32(2064)
	if v12 != 0 {
		goto L85
	} else {
		goto L86
	}
L83:
	;
	v484 = v12 + int32(2064)
	if v484 != 0 {
		goto L175
	} else {
		goto L176
	}
L84:
	;
	goto L103
L85:
	;
	v193 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v193)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v193
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 1))) = uint8(v193)
	v199 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 2))) = uint16(v199)
	goto L87
L86:
	;
	goto L87
L87:
	;
	if v188 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v201 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 2))) = uint16(v201)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 8, 4))) = v201
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 4, 1))) = uint8(v201)
	v207 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2, 2))) = uint16(v207)
	goto L90
L89:
	;
	goto L90
L90:
	;
	goto L92
L92:
	;
	goto L93
L93:
	;
	goto L95
L95:
	;
	goto L96
L96:
	;
	goto L98
L98:
	;
	goto L99
L99:
	;
	goto L101
L101:
	;
	goto L102
L102:
	;
	goto L84
L103:
	;
	v243 = v186 * int32(52)
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+int32(18537440))), 12, 4)))
	v248 = F_sp_read_radix(m, v12, v246, int32(16))
	mBase = m.M
	if v248 != 0 {
		v481 = v181
		goto L83
	} else {
		goto L104
	}
L104:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+int32(18537440))), 16, 4)))
	v255 = F_sp_read_radix(m, v12+int32(2064), v253, int32(16))
	mBase = m.M
	v256 = int32(0)
	v257 = base.B2i32(v255 == v256)
	if v178 == v256 {
		v310 = v257
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v311 = int32(0)
	v313 = base.B2i32(v178 != v311) & v310
	if v184 == v311 {
		goto L116
	} else {
		goto L117
	}
L106:
	;
	if v255 != 0 {
		v310 = v257
		goto L105
	} else {
		goto L107
	}
L107:
	;
	v260 = int32(0)
	v262, v262__h = 0x0, 0x0
	v263 = m.G0
	v265 = v263 - int32(352)
	m.G0 = v265
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v265, int32(16), v262, v262__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 40, 4))) = v260
	base.Simd_p_v128_store(m, v265, v260, v262, v262__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 32, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 28, 4))) = v265 + int32(48)
	v281 = int32(-173)
	if v185 == v260 {
		v304 = v281
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v310 = base.B2i32(v304 == int32(0))
	goto L105
L109:
	;
	m.G0 = v265 + int32(352)
	goto L108
L110:
	;
	if base.Ui32(int32(5)) < base.Ui32(v186) {
		v304 = v281
		goto L109
	} else {
		goto L111
	}
L111:
	;
	v291 = F_wc_ecc_curve_load(m, v186*int32(52)+int32(18537440), v265, int32(48))
	mBase = m.M
	if v291 != 0 {
		v302 = v291
		goto L112
	} else {
		goto L113
	}
L112:
	;
	F_wc_ecc_curve_free(m, v265)
	mBase = m.M
	v304 = v302
	goto L109
L113:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 20, 4)))
	v293 = F_sp_copy(m, v292, v185)
	mBase = m.M
	if v293 != 0 {
		v302 = v293
		goto L112
	} else {
		goto L114
	}
L114:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 24, 4)))
	v297 = F_sp_copy(m, v294, v185+int32(2060))
	mBase = m.M
	if v297 != 0 {
		v302 = v297
		goto L112
	} else {
		goto L115
	}
L115:
	;
	v301 = F_sp_set(m, v185+int32(4120), int32(1))
	mBase = m.M
	v302 = v301
	goto L112
L116:
	;
	if v313 != 0 {
		goto L153
	} else {
		goto L154
	}
L117:
	;
	if v180 == int32(0) {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	if v313 == int32(0) {
		goto L116
	} else {
		goto L119
	}
L119:
	;
	v320 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4124, 4))) = v320
	v325 = v12 + int32(4124)
	v327 = int32(-98)
	if v12 == v320 {
		v363 = v327
		goto L122
	} else {
		goto L123
	}
L120:
	;
	F_wc_ecc_del_point(m, v429)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L128
	} else {
		goto L152
	}
L121:
	;
	if v363 != 0 {
		v429 = v320
		v430 = v320
		goto L120
	} else {
		goto L127
	}
L122:
	;
	goto L121
L123:
	;
	if v325 == int32(0) {
		v363 = v327
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v332 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))))
	if v332 == int32(0) {
		v363 = v327
		goto L122
	} else {
		goto L125
	}
L125:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4)))
	if v337&int32(1) == int32(0) {
		v363 = v327
		goto L122
	} else {
		goto L126
	}
L126:
	;
	v342 = int32(2)
	v346 = v337*int32(3) ^ v342
	v347 = v346 * v337
	v350 = int32(1)
	v351 = v350 - v347
	v352 = v351 * v351
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4))) = (v342 - v347) * v346 * (v352 | v350) * (v352*v352 ^ int32(-1))
	v363 = int32(0)
	goto L122
L127:
	;
	v364 = F_wc_ecc_new_point(m)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	return int32(0)
L129:
	;
	if v364 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	F_wc_ecc_del_point(m, int32(0))
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L128
	} else {
		goto L133
	}
L131:
	;
	goto L132
L132:
	;
	v376 = F_wc_ecc_mulmod(m, v178, v185, v185, v12+int32(2064), v12, int32(0))
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L128
	} else {
		goto L134
	}
L133:
	;
	v481 = v320
	goto L83
L134:
	;
	if v376 != 0 {
		v429 = v364
		v430 = v320
		goto L120
	} else {
		goto L135
	}
L135:
	;
	v381 = F_wc_ecc_mulmod(m, v184, v180, v364, v12+int32(2064), v12, int32(0))
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L128
	} else {
		goto L136
	}
L136:
	;
	if v381 != 0 {
		v429 = v364
		v430 = v320
		goto L120
	} else {
		goto L137
	}
L137:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4124, 4)))
	v386 = int32(-170)
	if v364 == int32(0) {
		v423 = v386
		goto L139
	} else {
		goto L140
	}
L138:
	;
	if v423 != 0 {
		v429 = v364
		v430 = v320
		goto L120
	} else {
		goto L150
	}
L139:
	;
	goto L138
L140:
	;
	if v185 == int32(0) {
		v423 = v386
		goto L139
	} else {
		goto L141
	}
L141:
	;
	if v185 == int32(0) {
		v423 = v386
		goto L139
	} else {
		goto L142
	}
L142:
	;
	if v12 == int32(0) {
		v423 = v386
		goto L139
	} else {
		goto L143
	}
L143:
	;
	v395 = int32(-217)
	v396 = F_sp_cmp(m, v364, v12)
	mBase = m.M
	if v396 != int32(-1) {
		v423 = v395
		goto L139
	} else {
		goto L144
	}
L144:
	;
	v401 = F_sp_cmp(m, v364+int32(2060), v12)
	mBase = m.M
	if v401 != int32(-1) {
		v423 = v395
		goto L139
	} else {
		goto L145
	}
L145:
	;
	v406 = F_sp_cmp(m, v364+int32(4120), v12)
	mBase = m.M
	if v406 != int32(-1) {
		v423 = v395
		goto L139
	} else {
		goto L146
	}
L146:
	;
	v409 = F_sp_cmp(m, v185, v12)
	mBase = m.M
	if v409 != int32(-1) {
		v423 = v395
		goto L139
	} else {
		goto L147
	}
L147:
	;
	v414 = F_sp_cmp(m, v185+int32(2060), v12)
	mBase = m.M
	if v414 != int32(-1) {
		v423 = v395
		goto L139
	} else {
		goto L148
	}
L148:
	;
	v419 = F_sp_cmp(m, v185+int32(4120), v12)
	mBase = m.M
	if v419 != int32(-1) {
		v423 = v395
		goto L139
	} else {
		goto L149
	}
L149:
	;
	v422 = F__ecc_projective_add_point(m, v364, v185, v185, v12, v385)
	mBase = m.M
	v423 = v422
	goto L139
L150:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4124, 4)))
	v425 = F_ecc_map(m, v185, v12, v424)
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		goto L128
	} else {
		goto L151
	}
L151:
	;
	v429 = v364
	v430 = base.B2i32(v425 == int32(0))
	goto L120
L152:
	;
	v481 = v430
	goto L83
L153:
	;
	v436 = F_wc_ecc_mulmod(m, v178, v185, v185, v12+int32(2064), v12, int32(1))
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L128
	} else {
		goto L156
	}
L154:
	;
	goto L155
L155:
	;
	v440 = int32(0)
	if v184 == v440 {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	v481 = base.B2i32(v436 == int32(0))
	goto L83
L157:
	;
	if v310 == int32(0) {
		v481 = v440
		goto L83
	} else {
		goto L161
	}
L158:
	;
	v443 = int32(0)
	if base.B2i32(v180 != v443)&v310 == v443 {
		goto L157
	} else {
		goto L159
	}
L159:
	;
	v451 = F_wc_ecc_mulmod(m, v184, v180, v185, v12+int32(2064), v12, int32(1))
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L128
	} else {
		goto L160
	}
L160:
	;
	v481 = base.B2i32(v451 == int32(0))
	goto L83
L161:
	;
	if v185 != 0 {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	v464 = v185 + int32(2060)
	if v464 != 0 {
		goto L167
	} else {
		goto L168
	}
L163:
	;
	v457 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 2))) = uint16(v457)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4))) = v457
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 1))) = uint8(v457)
	goto L165
L164:
	;
	goto L165
L165:
	;
	goto L162
L166:
	;
	v472 = v185 + int32(4120)
	if v472 != 0 {
		goto L171
	} else {
		goto L172
	}
L167:
	;
	v465 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 2))) = uint16(v465)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 8, 4))) = v465
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 4, 1))) = uint8(v465)
	goto L169
L168:
	;
	goto L169
L169:
	;
	goto L166
L170:
	;
	v481 = int32(1)
	goto L83
L171:
	;
	v473 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 2))) = uint16(v473)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 8, 4))) = v473
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 1))) = uint8(v473)
	goto L173
L172:
	;
	goto L173
L173:
	;
	goto L170
L174:
	;
	if v12 != 0 {
		goto L182
	} else {
		goto L183
	}
L175:
	;
	v486 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 2))))
	if v486 == int32(0) {
		goto L178
	} else {
		goto L179
	}
L176:
	;
	goto L177
L177:
	;
	goto L174
L178:
	;
	v498 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 2))) = uint16(v498)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 8, 4))) = v498
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 4, 1))) = uint8(v498)
	goto L177
L179:
	;
	v490 = v486 << (uint(int32(2)) % 32)
	if v490 == int32(0) {
		goto L178
	} else {
		goto L180
	}
L180:
	;
	base.MemoryFill(m, v12+int32(2072), int32(0), v490)
	goto L178
L181:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v481)
	v526 = int32(0)
	if v481 == v526 {
		v545 = v526
		goto L1
	} else {
		goto L188
	}
L182:
	;
	v506 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))))
	if v506 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L183:
	;
	goto L184
L184:
	;
	goto L181
L185:
	;
	v518 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v518)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v518
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 1))) = uint8(v518)
	goto L184
L186:
	;
	v510 = v506 << (uint(int32(2)) % 32)
	if v510 == int32(0) {
		goto L185
	} else {
		goto L187
	}
L187:
	;
	base.MemoryFill(m, v12+int32(8), int32(0), v510)
	goto L185
L188:
	;
	v529 = F_ec_point_external_set(m, l1)
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L128
	} else {
		goto L189
	}
L189:
	;
	v545 = base.B2i32(v529 == int32(1))
	goto L1
}
func F_wolfSSL_EC_POINT_set_affine_coordinates_GFp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v310 int32
	_ = v310
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v360 int32
	_ = v360
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	v6 = int32(0)
	if l0 == v6 {
		v450 = v6
		goto L4
	} else {
		goto L5
	}
L1:
	;
	v460 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v460
	return v460
L2:
	;
	v456 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v456
	return v456
L3:
	;
	v452 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v452
	return v452
L4:
	;
	return v450
L5:
	;
	if l1 == int32(0) {
		v450 = v6
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if l3 == int32(0) {
		v450 = v6
		goto L4
	} else {
		goto L7
	}
L7:
	;
	if l2 == int32(0) {
		v450 = v6
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v17 == int32(0) {
		v450 = v6
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v20 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v24 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v52 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L13:
	;
	return int32(0)
L14:
	;
	if v24 == int32(0) {
		goto L3
	} else {
		goto L15
	}
L15:
	;
	v30 = int32(0)
	base.MemoryFill(m, v24, v30, int32(2068))
	v34 = v24 + int32(8)
	if v34 == v30 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v24
	goto L12
L17:
	;
	goto L16
L18:
	;
	goto L19
L19:
	;
	v38 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))) = uint16(v38)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4))) = v38
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 1))) = uint8(v38)
	v44 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 2, 2))) = uint16(v44)
	goto L16
L20:
	;
	v56 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L13
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v82 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L23:
	;
	if v56 == int32(0) {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	v60 = int32(0)
	base.MemoryFill(m, v56, v60, int32(2068))
	v64 = v56 + int32(8)
	if v64 == v60 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v56
	goto L22
L26:
	;
	goto L25
L27:
	;
	goto L28
L28:
	;
	v68 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))) = uint16(v68)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v68
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 1))) = uint8(v68)
	v74 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2, 2))) = uint16(v74)
	goto L25
L29:
	;
	v86 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L13
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v112 == int32(0) {
		v450 = v6
		goto L4
	} else {
		goto L38
	}
L32:
	;
	if v86 == int32(0) {
		goto L1
	} else {
		goto L33
	}
L33:
	;
	v90 = int32(0)
	base.MemoryFill(m, v86, v90, int32(2068))
	v94 = v86 + int32(8)
	if v94 == v90 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4))) = v94
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v86
	goto L31
L35:
	;
	goto L34
L36:
	;
	goto L37
L37:
	;
	v98 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 2))) = uint16(v98)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4))) = v98
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 1))) = uint8(v98)
	v104 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 2, 2))) = uint16(v104)
	goto L34
L38:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4)))
	if v115 == int32(0) {
		v450 = v6
		goto L4
	} else {
		goto L39
	}
L39:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v118 == int32(0) {
		v450 = v6
		goto L4
	} else {
		goto L40
	}
L40:
	;
	v121 = int32(0)
	v130 = base.B2i32(v118 == v121) | base.B2i32(v115 == v121)
	if v130 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	if v158 != 0 {
		v450 = v6
		goto L4
	} else {
		goto L57
	}
L42:
	;
	v131 = int32(-98)
	goto L44
L43:
	;
	v131 = v121
	goto L44
L44:
	;
	v133 = base.B2i32(v118 == v115)
	if v118 == v115 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v134 = v131
	goto L47
L46:
	;
	v134 = int32(-98)
	goto L47
L47:
	;
	if v118 == v115 {
		v158 = v134
		goto L48
	} else {
		goto L49
	}
L48:
	;
	goto L41
L49:
	;
	if v130 != 0 {
		v158 = v134
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 2))))
	v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2, 2))))
	if base.Ui32(v137) < base.Ui32(v136) {
		v158 = int32(-98)
		goto L48
	} else {
		goto L51
	}
L51:
	;
	if v136 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 2))) = uint16(v153)
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 1))) = uint8(v155)
	v158 = int32(0)
	goto L48
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = int32(0)
	goto L52
L54:
	;
	goto L55
L55:
	;
	v144 = v136 << (uint(int32(2)) % 32)
	if v144 == int32(0) {
		goto L52
	} else {
		goto L56
	}
L56:
	;
	v147 = int32(8)
	base.MemoryCopy(m, v115+v147, v118+v147, v144)
	goto L52
L57:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v160
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v162 == int32(0) {
		v450 = v6
		goto L4
	} else {
		goto L58
	}
L58:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4)))
	if v165 == int32(0) {
		v450 = v6
		goto L4
	} else {
		goto L59
	}
L59:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v168 == int32(0) {
		v450 = v6
		goto L4
	} else {
		goto L60
	}
L60:
	;
	v171 = int32(0)
	v180 = base.B2i32(v168 == v171) | base.B2i32(v165 == v171)
	if v180 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	if v208 != 0 {
		v450 = v6
		goto L4
	} else {
		goto L77
	}
L62:
	;
	v181 = int32(-98)
	goto L64
L63:
	;
	v181 = v171
	goto L64
L64:
	;
	v183 = base.B2i32(v168 == v165)
	if v168 == v165 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v184 = v181
	goto L67
L66:
	;
	v184 = int32(-98)
	goto L67
L67:
	;
	if v168 == v165 {
		v208 = v184
		goto L68
	} else {
		goto L69
	}
L68:
	;
	goto L61
L69:
	;
	if v180 != 0 {
		v208 = v184
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 2))))
	v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 2, 2))))
	if base.Ui32(v187) < base.Ui32(v186) {
		v208 = int32(-98)
		goto L68
	} else {
		goto L71
	}
L71:
	;
	if v186 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 2))) = uint16(v203)
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 1))) = uint8(v205)
	v208 = int32(0)
	goto L68
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4))) = int32(0)
	goto L72
L74:
	;
	goto L75
L75:
	;
	v194 = v186 << (uint(int32(2)) % 32)
	if v194 == int32(0) {
		goto L72
	} else {
		goto L76
	}
L76:
	;
	v197 = int32(8)
	base.MemoryCopy(m, v165+v197, v168+v197, v194)
	goto L72
L77:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = v210
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v212 == int32(0) {
		v450 = v6
		goto L4
	} else {
		goto L78
	}
L78:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
	if v215 == int32(0) {
		v450 = v6
		goto L4
	} else {
		goto L79
	}
L79:
	;
	if v215 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	if v229 != 0 {
		v450 = v6
		goto L4
	} else {
		goto L84
	}
L81:
	;
	v229 = int32(-98)
	goto L80
L82:
	;
	goto L83
L83:
	;
	v222 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 4, 1))) = uint8(v222)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 2))) = uint16(int32(1))
	v229 = v222
	goto L80
L84:
	;
	v230 = int32(0)
	v231 = int32(-1)
	if l1 == v230 {
		v384 = v231
		goto L85
	} else {
		goto L86
	}
L85:
	;
	if v384 != int32(1) {
		v450 = v6
		goto L4
	} else {
		goto L153
	}
L86:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v234 == int32(0) {
		v384 = v231
		goto L85
	} else {
		goto L87
	}
L87:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v237 != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v381)
	v384 = v380
	goto L85
L89:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 4, 4)))
	if v238 == int32(0) {
		v380 = v231
		v381 = v230
		goto L88
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v281 != 0 {
		goto L110
	} else {
		goto L111
	}
L92:
	;
	v241 = int32(0)
	v250 = base.B2i32(v238 == v241) | base.B2i32(v234 == v241)
	if v250 != 0 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	if v278 != 0 {
		v380 = v231
		v381 = v230
		goto L88
	} else {
		goto L109
	}
L94:
	;
	v251 = int32(-98)
	goto L96
L95:
	;
	v251 = v241
	goto L96
L96:
	;
	v253 = base.B2i32(v238 == v234)
	if v238 == v234 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v254 = v251
	goto L99
L98:
	;
	v254 = int32(-98)
	goto L99
L99:
	;
	if v238 == v234 {
		v278 = v254
		goto L100
	} else {
		goto L101
	}
L100:
	;
	goto L93
L101:
	;
	if v250 != 0 {
		v278 = v254
		goto L100
	} else {
		goto L102
	}
L102:
	;
	v256 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 2))))
	v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 2, 2))))
	if base.Ui32(v257) < base.Ui32(v256) {
		v278 = int32(-98)
		goto L100
	} else {
		goto L103
	}
L103:
	;
	if v256 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	v273 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 2))) = uint16(v273)
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 1))) = uint8(v275)
	v278 = int32(0)
	goto L100
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 8, 4))) = int32(0)
	goto L104
L106:
	;
	goto L107
L107:
	;
	v264 = v256 << (uint(int32(2)) % 32)
	if v264 == int32(0) {
		goto L104
	} else {
		goto L108
	}
L108:
	;
	v267 = int32(8)
	base.MemoryCopy(m, v234+v267, v238+v267, v264)
	goto L104
L109:
	;
	goto L91
L110:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 4, 4)))
	if v282 == int32(0) {
		v380 = v231
		v381 = v230
		goto L88
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v327 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L113:
	;
	v286 = v234 + int32(2060)
	v287 = int32(0)
	v296 = base.B2i32(v282 == v287) | base.B2i32(v286 == v287)
	if v296 != 0 {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	if v324 != 0 {
		v380 = v231
		v381 = v230
		goto L88
	} else {
		goto L130
	}
L115:
	;
	v297 = int32(-98)
	goto L117
L116:
	;
	v297 = v287
	goto L117
L117:
	;
	v299 = base.B2i32(v282 == v286)
	if v282 == v286 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v300 = v297
	goto L120
L119:
	;
	v300 = int32(-98)
	goto L120
L120:
	;
	if v282 == v286 {
		v324 = v300
		goto L121
	} else {
		goto L122
	}
L121:
	;
	goto L114
L122:
	;
	if v296 != 0 {
		v324 = v300
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v302 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 2))))
	v303 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 2, 2))))
	if base.Ui32(v303) < base.Ui32(v302) {
		v324 = int32(-98)
		goto L121
	} else {
		goto L124
	}
L124:
	;
	if v302 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	v319 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 2))) = uint16(v319)
	v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 4, 1))) = uint8(v321)
	v324 = int32(0)
	goto L121
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 8, 4))) = int32(0)
	goto L125
L127:
	;
	goto L128
L128:
	;
	v310 = v302 << (uint(int32(2)) % 32)
	if v310 == int32(0) {
		goto L125
	} else {
		goto L129
	}
L129:
	;
	base.MemoryCopy(m, v234+int32(2068), v282+int32(8), v310)
	goto L125
L130:
	;
	goto L112
L131:
	;
	v330 = int32(1)
	v380 = v330
	v381 = v330
	goto L88
L132:
	;
	goto L133
L133:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4)))
	if v332 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v380 = int32(-1)
	v381 = v230
	goto L88
L135:
	;
	v336 = v234 + int32(4120)
	v337 = int32(0)
	v346 = base.B2i32(v332 == v337) | base.B2i32(v336 == v337)
	if v346 != 0 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	if v374 != 0 {
		goto L134
	} else {
		goto L152
	}
L137:
	;
	v347 = int32(-98)
	goto L139
L138:
	;
	v347 = v337
	goto L139
L139:
	;
	v349 = base.B2i32(v332 == v336)
	if v332 == v336 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v350 = v347
	goto L142
L141:
	;
	v350 = int32(-98)
	goto L142
L142:
	;
	if v332 == v336 {
		v374 = v350
		goto L143
	} else {
		goto L144
	}
L143:
	;
	goto L136
L144:
	;
	if v346 != 0 {
		v374 = v350
		goto L143
	} else {
		goto L145
	}
L145:
	;
	v352 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 2))))
	v353 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 2, 2))))
	if base.Ui32(v353) < base.Ui32(v352) {
		v374 = int32(-98)
		goto L143
	} else {
		goto L146
	}
L146:
	;
	if v352 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 2))) = uint16(v369)
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 4, 1))) = uint8(v371)
	v374 = int32(0)
	goto L143
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 8, 4))) = int32(0)
	goto L147
L149:
	;
	goto L150
L150:
	;
	v360 = v352 << (uint(int32(2)) % 32)
	if v360 == int32(0) {
		goto L147
	} else {
		goto L151
	}
L151:
	;
	base.MemoryCopy(m, v234+int32(4128), v332+int32(8), v360)
	goto L147
L152:
	;
	v376 = int32(1)
	v380 = v376
	v381 = v376
	goto L88
L153:
	;
	v389 = int32(0)
	if l0 == v389 {
		v440 = v389
		goto L155
	} else {
		goto L156
	}
L154:
	;
	v450 = v444
	goto L4
L155:
	;
	v444 = v440
	goto L154
L156:
	;
	if l1 == int32(0) {
		v440 = v389
		goto L155
	} else {
		goto L157
	}
L157:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	if v395 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v398 == int32(0) {
		v440 = v389
		goto L155
	} else {
		goto L161
	}
L159:
	;
	goto L160
L160:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v437 = F_wc_ecc_point_is_on_curve(m, v435, v436)
	mBase = m.M
	v440 = base.B2i32(v437 == int32(0))
	goto L155
L161:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v401 != 0 {
		goto L164
	} else {
		goto L165
	}
L162:
	;
	v431 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v431)
	goto L160
L163:
	;
	v427 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v427)
	v444 = v427
	goto L154
L164:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 4, 4)))
	if v402 == int32(0) {
		goto L163
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v407 != 0 {
		goto L169
	} else {
		goto L170
	}
L167:
	;
	v405 = F_sp_copy(m, v402, v398)
	mBase = m.M
	if v405 != 0 {
		goto L163
	} else {
		goto L168
	}
L168:
	;
	goto L166
L169:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 4, 4)))
	if v408 == int32(0) {
		goto L163
	} else {
		goto L172
	}
L170:
	;
	goto L171
L171:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v415 == int32(0) {
		goto L162
	} else {
		goto L174
	}
L172:
	;
	v413 = F_sp_copy(m, v408, v398+int32(2060))
	mBase = m.M
	if v413 != 0 {
		goto L163
	} else {
		goto L173
	}
L173:
	;
	goto L171
L174:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 4, 4)))
	if v418 == int32(0) {
		goto L163
	} else {
		goto L175
	}
L175:
	;
	v423 = F_sp_copy(m, v418, v398+int32(4120))
	mBase = m.M
	if v423 == int32(0) {
		goto L162
	} else {
		goto L176
	}
L176:
	;
	goto L163
}
