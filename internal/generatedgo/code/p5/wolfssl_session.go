package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_SESSION_dup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v271 int32
	_ = v271
	v2 = int32(0)
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	if l0 == v2 {
		v74 = v2
	} else {
		if base.Ui32(l0) < base.Ui32(int32(18978080)) {
			v74 = l0
		} else {
			if base.Ui32(int32(18995680)) <= base.Ui32(l0) {
				v74 = l0
			} else {
				v19 = F_wc_LockMutex(m, int32(18978048))
				mBase = m.M
				if v19 != 0 {
					v74 = v2
				} else {
					v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
					if base.Ui32(int32(10)) < base.Ui32(v20) {
						v68 = v2
					} else {
						v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
						if base.Ui32(int32(2)) < base.Ui32(v23) {
							v68 = v2
						} else {
							v26 = base.AtomicFence(m)
							v28 = F_wc_LockMutex(m, int32(18970800))
							mBase = m.M
							if v28 != 0 {
								v68 = v2
							} else {
								v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
								v30 = base.AtomicFence(m)
								v37 = v20*int32(656) + int32(18970832) + v29*int32(216)
								v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 108, 1))))
								if v38 == int32(0) {
									v63 = v2
								} else {
									v46 = F_wc_Md5Hash(m, v37+int32(76), int32(32), v10)
									mBase = m.M
									if v46 != 0 {
										v63 = v2
									} else {
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
										v55 = int32(8)
										if v48 == int32(base.Ui32((v49^base.I32_rotr(v49, int32(16)))&int32(-16711936))>>(uint(v55)%32))^base.I32_rotr(v49, v55) {
											v61 = v37 + int32(8)
										} else {
											v61 = int32(0)
										}
										v63 = v61
									}
								}
								v66 = F_wc_UnLockMutex(m, int32(18970800))
								mBase = m.M
								v68 = v63
							}
						}
					}
					v72 = F_wc_UnLockMutex(m, int32(18978048))
					mBase = m.M
					v74 = v68
				}
			}
		}
	}
	m.G0 = v10 - int32(-64)
	if v74 == int32(0) {
		return int32(0)
	} else {
		v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 52, 4)))
		v84 = F_wolfSSL_Malloc(m, int32(216))
		mBase = m.M
		v87 = m.ExcPending
		if v87 != 0 {
			return int32(0)
		} else {
			if v84 == int32(0) {
				return int32(0)
			} else {
				v90 = int32(0)
				base.MemoryFill(m, v84, v90, int32(216))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+int32(8))), 0, 4))) = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 52, 4))) = v82
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 8))) = int64(-4294967293)
				v104 = m.G0
				v106 = v104 + int32(-64)
				m.G0 = v106
				if v74 == v90 {
					v170 = v90
				} else {
					if base.Ui32(v74) < base.Ui32(int32(18978080)) {
						v170 = v74
					} else {
						if base.Ui32(int32(18995680)) <= base.Ui32(v74) {
							v170 = v74
						} else {
							v115 = F_wc_LockMutex(m, int32(18978048))
							mBase = m.M
							if v115 != 0 {
								v170 = v90
							} else {
								v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))))
								if base.Ui32(int32(10)) < base.Ui32(v116) {
									v164 = v90
								} else {
									v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2, 2))))
									if base.Ui32(int32(2)) < base.Ui32(v119) {
										v164 = v90
									} else {
										v122 = base.AtomicFence(m)
										v124 = F_wc_LockMutex(m, int32(18970800))
										mBase = m.M
										if v124 != 0 {
											v164 = v90
										} else {
											v125 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2, 2))))
											v126 = base.AtomicFence(m)
											v133 = v116*int32(656) + int32(18970832) + v125*int32(216)
											v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 108, 1))))
											if v134 == int32(0) {
												v159 = v90
											} else {
												v142 = F_wc_Md5Hash(m, v133+int32(76), int32(32), v106)
												mBase = m.M
												if v142 != 0 {
													v159 = v90
												} else {
													v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
													v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
													v151 = int32(8)
													if v144 == int32(base.Ui32((v145^base.I32_rotr(v145, int32(16)))&int32(-16711936))>>(uint(v151)%32))^base.I32_rotr(v145, v151) {
														v157 = v133 + int32(8)
													} else {
														v157 = int32(0)
													}
													v159 = v157
												}
											}
											v162 = F_wc_UnLockMutex(m, int32(18970800))
											mBase = m.M
											v164 = v159
										}
									}
								}
								v168 = F_wc_UnLockMutex(m, int32(18978048))
								mBase = m.M
								v170 = v164
							}
						}
					}
				}
				m.G0 = v106 - int32(-64)
				v176 = int32(0)
				v180 = m.G0
				v182 = v180 + int32(-64)
				m.G0 = v182
				if v84 == v176 {
					v246 = v176
				} else {
					if base.Ui32(v84) < base.Ui32(int32(18978080)) {
						v246 = v84
					} else {
						if base.Ui32(int32(18995680)) <= base.Ui32(v84) {
							v246 = v84
						} else {
							v191 = F_wc_LockMutex(m, int32(18978048))
							mBase = m.M
							if v191 != 0 {
								v246 = v176
							} else {
								v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 2))))
								if base.Ui32(int32(10)) < base.Ui32(v192) {
									v240 = v176
								} else {
									v195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 2, 2))))
									if base.Ui32(int32(2)) < base.Ui32(v195) {
										v240 = v176
									} else {
										v198 = base.AtomicFence(m)
										v200 = F_wc_LockMutex(m, int32(18970800))
										mBase = m.M
										if v200 != 0 {
											v240 = v176
										} else {
											v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 2, 2))))
											v202 = base.AtomicFence(m)
											v209 = v192*int32(656) + int32(18970832) + v201*int32(216)
											v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 108, 1))))
											if v210 == int32(0) {
												v235 = v176
											} else {
												v218 = F_wc_Md5Hash(m, v209+int32(76), int32(32), v182)
												mBase = m.M
												if v218 != 0 {
													v235 = v176
												} else {
													v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
													v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
													v227 = int32(8)
													if v220 == int32(base.Ui32((v221^base.I32_rotr(v221, int32(16)))&int32(-16711936))>>(uint(v227)%32))^base.I32_rotr(v221, v227) {
														v233 = v209 + int32(8)
													} else {
														v233 = int32(0)
													}
													v235 = v233
												}
											}
											v238 = F_wc_UnLockMutex(m, int32(18970800))
											mBase = m.M
											v240 = v235
										}
									}
								}
								v244 = F_wc_UnLockMutex(m, int32(18978048))
								mBase = m.M
								v246 = v240
							}
						}
					}
				}
				m.G0 = v182 - int32(-64)
				if v170 == int32(0) {
					F_wolfSSL_FreeSession(m, v84, v84)
					mBase = m.M
					v271 = m.ExcPending
					if v271 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					if v246 == int32(0) {
						F_wolfSSL_FreeSession(m, v84, v84)
						mBase = m.M
						v271 = m.ExcPending
						if v271 != 0 {
							return int32(0)
						} else {
							return int32(0)
						}
					} else {
						if v246 == v170 {
							F_wolfSSL_FreeSession(m, v84, v84)
							mBase = m.M
							v271 = m.ExcPending
							if v271 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						} else {
							v257 = int32(56)
							base.MemoryCopy(m, v246+v257, v170+v257, int32(160))
							v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
							if v263 == int32(2) {
								return v84
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 4, 4))) = int32(-1)
								return v84
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_SESSION_get_id(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	if l0 == v3 {
		v74 = v3
	} else {
		if base.Ui32(l0) < base.Ui32(int32(18978080)) {
			v74 = l0
		} else {
			if base.Ui32(int32(18995680)) <= base.Ui32(l0) {
				v74 = l0
			} else {
				v19 = F_wc_LockMutex(m, int32(18978048))
				mBase = m.M
				if v19 != 0 {
					v74 = v3
				} else {
					v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
					if base.Ui32(int32(10)) < base.Ui32(v20) {
						v68 = v3
					} else {
						v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
						if base.Ui32(int32(2)) < base.Ui32(v23) {
							v68 = v3
						} else {
							v26 = base.AtomicFence(m)
							v28 = F_wc_LockMutex(m, int32(18970800))
							mBase = m.M
							if v28 != 0 {
								v68 = v3
							} else {
								v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
								v30 = base.AtomicFence(m)
								v37 = v20*int32(656) + int32(18970832) + v29*int32(216)
								v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 108, 1))))
								if v38 == int32(0) {
									v63 = v3
								} else {
									v46 = F_wc_Md5Hash(m, v37+int32(76), int32(32), v10)
									mBase = m.M
									if v46 != 0 {
										v63 = v3
									} else {
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
										v55 = int32(8)
										if v48 == int32(base.Ui32((v49^base.I32_rotr(v49, int32(16)))&int32(-16711936))>>(uint(v55)%32))^base.I32_rotr(v49, v55) {
											v61 = v37 + int32(8)
										} else {
											v61 = int32(0)
										}
										v63 = v61
									}
								}
								v66 = F_wc_UnLockMutex(m, int32(18970800))
								mBase = m.M
								v68 = v63
							}
						}
					}
					v72 = F_wc_UnLockMutex(m, int32(18978048))
					mBase = m.M
					v74 = v68
				}
			}
		}
	}
	m.G0 = v10 - int32(-64)
	if l1 == int32(0) {
		v88 = v3
	} else {
		if v74 == int32(0) {
			v88 = v3
		} else {
			v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 100, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v84
			v88 = v74 + int32(68)
		}
	}
	return v88
}
