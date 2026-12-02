package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F_MakeSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v262 int32
	_ = v262
	v11 = m.G0
	v13 = v11 - int32(192)
	m.G0 = v13
	if l4|l5 != 0 {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		switch v17 {
		case 0, 1:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(1)
			v21 = F_wolfSSL_Malloc(m, int32(64))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v21
				if v21 == int32(0) {
					v228 = int32(-125)
					if l4 == int32(0) {
						v246 = v228
						v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v248 != 0 {
							F_wolfSSL_Free(m, v248)
							mBase = m.M
							v250 = m.ExcPending
							if v250 != 0 {
								return int32(0)
							} else {
								v251 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
								v262 = v246
								m.G0 = v13 + int32(192)
								return v262
							}
						} else {
							v251 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
							v262 = v246
							m.G0 = v13 + int32(192)
							return v262
						}
					} else {
						v235 = v228
						v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v237 != 0 {
							F_wolfSSL_Free(m, v237)
							mBase = m.M
							v239 = m.ExcPending
							if v239 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
								v246 = v235
								v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if v248 != 0 {
									F_wolfSSL_Free(m, v248)
									mBase = m.M
									v250 = m.ExcPending
									if v250 != 0 {
										return int32(0)
									} else {
										v251 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
										v262 = v246
										m.G0 = v13 + int32(192)
										return v262
									}
								} else {
									v251 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
									v262 = v246
									m.G0 = v13 + int32(192)
									return v262
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
							v246 = v235
							v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v248 != 0 {
								F_wolfSSL_Free(m, v248)
								mBase = m.M
								v250 = m.ExcPending
								if v250 != 0 {
									return int32(0)
								} else {
									v251 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
									v262 = v246
									m.G0 = v13 + int32(192)
									return v262
								}
							} else {
								v251 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
								v262 = v246
								m.G0 = v13 + int32(192)
								return v262
							}
						}
					}
				} else {
					v30 = l0 + int32(20)
					v32 = l0 + int32(16)
					v33 = int32(0)
					v34 = int32(-2)
					if l8 <= int32(2025223205) {
						if l8 <= int32(1280016918) {
							if l8 == int32(826901015) {
								v65 = F_wc_ShaHash_ex(m, l1, l2, v21, v33, v34)
								mBase = m.M
								if v65 != 0 {
									v92 = v65
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(2097410353)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(20)
									v92 = int32(0)
								}
								v94 = v92
							} else {
								if l8 == int32(827032082) {
									v65 = F_wc_ShaHash_ex(m, l1, l2, v21, v33, v34)
									mBase = m.M
									if v65 != 0 {
										v92 = v65
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(2097410353)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(20)
										v92 = int32(0)
									}
									v94 = v92
								} else {
									if l8 != int32(1246462487) {
										v94 = int32(-232)
									} else {
										v85 = F_wc_Sha512Hash_ex(m, l1, l2, v21, v33, v34)
										mBase = m.M
										if v85 != 0 {
											v92 = v85
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(2092137209)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(64)
											v92 = int32(0)
										}
										v94 = v92
									}
								}
							}
						} else {
							if l8 == int32(1280016919) {
								v70 = F_wc_Sha256Hash_ex(m, l1, l2, v21, v33, v34)
								mBase = m.M
								if v70 != 0 {
									v92 = v70
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(2092137211)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(32)
									v92 = int32(0)
								}
								v94 = v92
							} else {
								if l8 == int32(1296794135) {
									v75 = F_wc_Sha384Hash_ex(m, l1, l2, v21, v33, v34)
									mBase = m.M
									if v75 != 0 {
										v92 = v75
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(2092137208)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(48)
										v92 = int32(0)
									}
									v94 = v92
								} else {
									if l8 != int32(1330348567) {
										v94 = int32(-232)
									} else {
										v80 = F_wc_Sha224Hash_ex(m, l1, l2, v21, v33, v34)
										mBase = m.M
										if v80 != 0 {
											v92 = v80
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(2092137214)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(28)
											v92 = int32(0)
										}
										v94 = v92
									}
								}
							}
						}
					} else {
						switch l8 - int32(2025223206) {
						case 0:
							v60 = F_wc_Md5Hash_ex(m, l1, l2, v21, v33, v34)
							mBase = m.M
							if v60 != 0 {
								v92 = v60
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(55217117)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(16)
								v92 = int32(0)
							}
							v94 = v92
						case 1:
							v65 = F_wc_ShaHash_ex(m, l1, l2, v21, v33, v34)
							mBase = m.M
							if v65 != 0 {
								v92 = v65
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(2097410353)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(20)
								v92 = int32(0)
							}
							v94 = v92
						case 2, 4, 5, 7:
							v94 = int32(-232)
						case 3:
							v70 = F_wc_Sha256Hash_ex(m, l1, l2, v21, v33, v34)
							mBase = m.M
							if v70 != 0 {
								v92 = v70
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(2092137211)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(32)
								v92 = int32(0)
							}
							v94 = v92
						case 6:
							v80 = F_wc_Sha224Hash_ex(m, l1, l2, v21, v33, v34)
							mBase = m.M
							if v80 != 0 {
								v92 = v80
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(2092137214)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(28)
								v92 = int32(0)
							}
							v94 = v92
						case 8:
							v75 = F_wc_Sha384Hash_ex(m, l1, l2, v21, v33, v34)
							mBase = m.M
							if v75 != 0 {
								v92 = v75
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(2092137208)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(48)
								v92 = int32(0)
							}
							v94 = v92
						case 9:
							v85 = F_wc_Sha512Hash_ex(m, l1, l2, v21, v33, v34)
							mBase = m.M
							if v85 != 0 {
								v92 = v85
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(2092137209)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(64)
								v92 = int32(0)
							}
							v94 = v92
						default:
							if l8 == int32(2108914424) {
								v70 = F_wc_Sha256Hash_ex(m, l1, l2, v21, v33, v34)
								mBase = m.M
								if v70 != 0 {
									v92 = v70
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(2092137211)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(32)
									v92 = int32(0)
								}
								v94 = v92
							} else {
								if l8 == int32(2140104148) {
									v92 = int32(0)
									v94 = v92
								} else {
									v94 = int32(-232)
								}
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(2)
					if v94 != 0 {
						v228 = v94
						if l4 == int32(0) {
							v246 = v228
							v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v248 != 0 {
								F_wolfSSL_Free(m, v248)
								mBase = m.M
								v250 = m.ExcPending
								if v250 != 0 {
									return int32(0)
								} else {
									v251 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
									v262 = v246
									m.G0 = v13 + int32(192)
									return v262
								}
							} else {
								v251 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
								v262 = v246
								m.G0 = v13 + int32(192)
								return v262
							}
						} else {
							v235 = v228
							v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v237 != 0 {
								F_wolfSSL_Free(m, v237)
								mBase = m.M
								v239 = m.ExcPending
								if v239 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
									v246 = v235
									v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v248 != 0 {
										F_wolfSSL_Free(m, v248)
										mBase = m.M
										v250 = m.ExcPending
										if v250 != 0 {
											return int32(0)
										} else {
											v251 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
											v262 = v246
											m.G0 = v13 + int32(192)
											return v262
										}
									} else {
										v251 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
										v262 = v246
										m.G0 = v13 + int32(192)
										return v262
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
								v246 = v235
								v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if v248 != 0 {
									F_wolfSSL_Free(m, v248)
									mBase = m.M
									v250 = m.ExcPending
									if v250 != 0 {
										return int32(0)
									} else {
										v251 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
										v262 = v246
										m.G0 = v13 + int32(192)
										return v262
									}
								} else {
									v251 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
									v262 = v246
									m.G0 = v13 + int32(192)
									return v262
								}
							}
						}
					} else {
						if l4 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(3)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = int32(1024)
							if l5 == int32(0) {
								v246 = int32(-133)
								v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if v248 != 0 {
									F_wolfSSL_Free(m, v248)
									mBase = m.M
									v250 = m.ExcPending
									if v250 != 0 {
										return int32(0)
									} else {
										v251 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
										v262 = v246
										m.G0 = v13 + int32(192)
										return v262
									}
								} else {
									v251 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
									v262 = v246
									m.G0 = v13 + int32(192)
									return v262
								}
							} else {
								v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v216 = F_wc_ecc_sign_hash(m, v212, v213, l3, v13+int32(80), l7, l5)
								mBase = m.M
								v217 = m.ExcPending
								if v217 != 0 {
									return int32(0)
								} else {
									v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4)))
									v221 = v218
									v222 = v216
									if v222 != 0 {
										v224 = v222
									} else {
										v224 = v221
									}
									v228 = v224
									if l4 == int32(0) {
										v246 = v228
										v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if v248 != 0 {
											F_wolfSSL_Free(m, v248)
											mBase = m.M
											v250 = m.ExcPending
											if v250 != 0 {
												return int32(0)
											} else {
												v251 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
												v262 = v246
												m.G0 = v13 + int32(192)
												return v262
											}
										} else {
											v251 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
											v262 = v246
											m.G0 = v13 + int32(192)
											return v262
										}
									} else {
										v235 = v228
										v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										if v237 != 0 {
											F_wolfSSL_Free(m, v237)
											mBase = m.M
											v239 = m.ExcPending
											if v239 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
												v246 = v235
												v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												if v248 != 0 {
													F_wolfSSL_Free(m, v248)
													mBase = m.M
													v250 = m.ExcPending
													if v250 != 0 {
														return int32(0)
													} else {
														v251 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
														v262 = v246
														m.G0 = v13 + int32(192)
														return v262
													}
												} else {
													v251 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
													v262 = v246
													m.G0 = v13 + int32(192)
													return v262
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
											v246 = v235
											v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											if v248 != 0 {
												F_wolfSSL_Free(m, v248)
												mBase = m.M
												v250 = m.ExcPending
												if v250 != 0 {
													return int32(0)
												} else {
													v251 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
													v262 = v246
													m.G0 = v13 + int32(192)
													return v262
												}
											} else {
												v251 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
												v262 = v246
												m.G0 = v13 + int32(192)
												return v262
											}
										}
									}
								}
							}
						} else {
							v105 = F_wolfSSL_Malloc(m, int32(100))
							mBase = m.M
							v106 = m.ExcPending
							if v106 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v105
								if v105 == int32(0) {
									v235 = int32(-125)
									v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									if v237 != 0 {
										F_wolfSSL_Free(m, v237)
										mBase = m.M
										v239 = m.ExcPending
										if v239 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
											v246 = v235
											v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											if v248 != 0 {
												F_wolfSSL_Free(m, v248)
												mBase = m.M
												v250 = m.ExcPending
												if v250 != 0 {
													return int32(0)
												} else {
													v251 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
													v262 = v246
													m.G0 = v13 + int32(192)
													return v262
												}
											} else {
												v251 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
												v262 = v246
												m.G0 = v13 + int32(192)
												return v262
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
										v246 = v235
										v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if v248 != 0 {
											F_wolfSSL_Free(m, v248)
											mBase = m.M
											v250 = m.ExcPending
											if v250 != 0 {
												return int32(0)
											} else {
												v251 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
												v262 = v246
												m.G0 = v13 + int32(192)
												return v262
											}
										} else {
											v251 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
											v262 = v246
											m.G0 = v13 + int32(192)
											return v262
										}
									}
								} else {
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									v114 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4))) = v114
									base.MemoryFill(m, v13+int32(80), v114, int32(100))
									switch v113 - int32(2092137208) {
									case 0:
										v139 = int32(15937839)
										v141 = v139
										v142 = int32(9)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v142
										v144 = v141
									case 1:
										v139 = int32(15937866)
										v141 = v139
										v142 = int32(9)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v142
										v144 = v141
									case 2, 5:
										v144 = v114
									case 3:
										v139 = int32(15937830)
										v141 = v139
										v142 = int32(9)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v142
										v144 = v141
									case 4:
										v139 = int32(15937857)
										v141 = v139
										v142 = int32(9)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v142
										v144 = v141
									case 6:
										v139 = int32(15937821)
										v141 = v139
										v142 = int32(9)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v142
										v144 = v141
									case 7:
										v139 = int32(15937848)
										v141 = v139
										v142 = int32(9)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v142
										v144 = v141
									default:
										if v113 == int32(55217117) {
											v141 = int32(15937808)
											v142 = int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v142
											v144 = v141
										} else {
											if v113 != int32(2097410353) {
												v144 = v114
											} else {
												v141 = int32(15937816)
												v142 = int32(5)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v142
												v144 = v141
											}
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 4))) = v144
									if v112 == v105 {
										if v111 != 0 {
											base.MemoryCopy(m, v13, v112, v111)
										} else {
										}
										v148 = v13
									} else {
										v148 = v112
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 172, 4))) = v111
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 168, 4))) = v148
									v151 = int32(0)
									v158 = F_SizeASN_Items(m, int32(15938624), v13+int32(80), int32(5), v13+int32(76))
									mBase = m.M
									if v158 == v151 {
										v165 = F_SetASN_Items(m, int32(15938624), v13+int32(80), int32(5), v105)
										mBase = m.M
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
										v167 = v166
									} else {
										v167 = v151
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(3)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v167
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = int32(1024)
									v184 = int32(1024)
									v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									v188 = F_wc_RsaSSL_Sign(m, v185, v186, l3, v184, l4, l7)
									mBase = m.M
									v189 = m.ExcPending
									if v189 != 0 {
										return int32(0)
									} else {
										if v188 <= int32(0) {
											v221 = v184
											v222 = v188
											if v222 != 0 {
												v224 = v222
											} else {
												v224 = v221
											}
											v228 = v224
											if l4 == int32(0) {
												v246 = v228
												v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												if v248 != 0 {
													F_wolfSSL_Free(m, v248)
													mBase = m.M
													v250 = m.ExcPending
													if v250 != 0 {
														return int32(0)
													} else {
														v251 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
														v262 = v246
														m.G0 = v13 + int32(192)
														return v262
													}
												} else {
													v251 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
													v262 = v246
													m.G0 = v13 + int32(192)
													return v262
												}
											} else {
												v235 = v228
												v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												if v237 != 0 {
													F_wolfSSL_Free(m, v237)
													mBase = m.M
													v239 = m.ExcPending
													if v239 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
														v246 = v235
														v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														if v248 != 0 {
															F_wolfSSL_Free(m, v248)
															mBase = m.M
															v250 = m.ExcPending
															if v250 != 0 {
																return int32(0)
															} else {
																v251 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
																v262 = v246
																m.G0 = v13 + int32(192)
																return v262
															}
														} else {
															v251 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
															v262 = v246
															m.G0 = v13 + int32(192)
															return v262
														}
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
													v246 = v235
													v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													if v248 != 0 {
														F_wolfSSL_Free(m, v248)
														mBase = m.M
														v250 = m.ExcPending
														if v250 != 0 {
															return int32(0)
														} else {
															v251 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
															v262 = v246
															m.G0 = v13 + int32(192)
															return v262
														}
													} else {
														v251 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
														v262 = v246
														m.G0 = v13 + int32(192)
														return v262
													}
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = v188
											v235 = v188
											v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if v237 != 0 {
												F_wolfSSL_Free(m, v237)
												mBase = m.M
												v239 = m.ExcPending
												if v239 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
													v246 = v235
													v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													if v248 != 0 {
														F_wolfSSL_Free(m, v248)
														mBase = m.M
														v250 = m.ExcPending
														if v250 != 0 {
															return int32(0)
														} else {
															v251 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
															v262 = v246
															m.G0 = v13 + int32(192)
															return v262
														}
													} else {
														v251 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
														v262 = v246
														m.G0 = v13 + int32(192)
														return v262
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
												v246 = v235
												v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												if v248 != 0 {
													F_wolfSSL_Free(m, v248)
													mBase = m.M
													v250 = m.ExcPending
													if v250 != 0 {
														return int32(0)
													} else {
														v251 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
														v262 = v246
														m.G0 = v13 + int32(192)
														return v262
													}
												} else {
													v251 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
													v262 = v246
													m.G0 = v13 + int32(192)
													return v262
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
		case 2:
			if l4 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(3)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = int32(1024)
				if l5 == int32(0) {
					v246 = int32(-133)
					v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v248 != 0 {
						F_wolfSSL_Free(m, v248)
						mBase = m.M
						v250 = m.ExcPending
						if v250 != 0 {
							return int32(0)
						} else {
							v251 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
							v262 = v246
							m.G0 = v13 + int32(192)
							return v262
						}
					} else {
						v251 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
						v262 = v246
						m.G0 = v13 + int32(192)
						return v262
					}
				} else {
					v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v216 = F_wc_ecc_sign_hash(m, v212, v213, l3, v13+int32(80), l7, l5)
					mBase = m.M
					v217 = m.ExcPending
					if v217 != 0 {
						return int32(0)
					} else {
						v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4)))
						v221 = v218
						v222 = v216
						if v222 != 0 {
							v224 = v222
						} else {
							v224 = v221
						}
						v228 = v224
						if l4 == int32(0) {
							v246 = v228
							v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v248 != 0 {
								F_wolfSSL_Free(m, v248)
								mBase = m.M
								v250 = m.ExcPending
								if v250 != 0 {
									return int32(0)
								} else {
									v251 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
									v262 = v246
									m.G0 = v13 + int32(192)
									return v262
								}
							} else {
								v251 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
								v262 = v246
								m.G0 = v13 + int32(192)
								return v262
							}
						} else {
							v235 = v228
							v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v237 != 0 {
								F_wolfSSL_Free(m, v237)
								mBase = m.M
								v239 = m.ExcPending
								if v239 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
									v246 = v235
									v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v248 != 0 {
										F_wolfSSL_Free(m, v248)
										mBase = m.M
										v250 = m.ExcPending
										if v250 != 0 {
											return int32(0)
										} else {
											v251 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
											v262 = v246
											m.G0 = v13 + int32(192)
											return v262
										}
									} else {
										v251 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
										v262 = v246
										m.G0 = v13 + int32(192)
										return v262
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
								v246 = v235
								v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if v248 != 0 {
									F_wolfSSL_Free(m, v248)
									mBase = m.M
									v250 = m.ExcPending
									if v250 != 0 {
										return int32(0)
									} else {
										v251 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
										v262 = v246
										m.G0 = v13 + int32(192)
										return v262
									}
								} else {
									v251 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
									v262 = v246
									m.G0 = v13 + int32(192)
									return v262
								}
							}
						}
					}
				}
			} else {
				v105 = F_wolfSSL_Malloc(m, int32(100))
				mBase = m.M
				v106 = m.ExcPending
				if v106 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v105
					if v105 == int32(0) {
						v235 = int32(-125)
						v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v237 != 0 {
							F_wolfSSL_Free(m, v237)
							mBase = m.M
							v239 = m.ExcPending
							if v239 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
								v246 = v235
								v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if v248 != 0 {
									F_wolfSSL_Free(m, v248)
									mBase = m.M
									v250 = m.ExcPending
									if v250 != 0 {
										return int32(0)
									} else {
										v251 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
										v262 = v246
										m.G0 = v13 + int32(192)
										return v262
									}
								} else {
									v251 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
									v262 = v246
									m.G0 = v13 + int32(192)
									return v262
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
							v246 = v235
							v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v248 != 0 {
								F_wolfSSL_Free(m, v248)
								mBase = m.M
								v250 = m.ExcPending
								if v250 != 0 {
									return int32(0)
								} else {
									v251 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
									v262 = v246
									m.G0 = v13 + int32(192)
									return v262
								}
							} else {
								v251 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
								v262 = v246
								m.G0 = v13 + int32(192)
								return v262
							}
						}
					} else {
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v114 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4))) = v114
						base.MemoryFill(m, v13+int32(80), v114, int32(100))
						switch v113 - int32(2092137208) {
						case 0:
							v139 = int32(15937839)
							v141 = v139
							v142 = int32(9)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v142
							v144 = v141
						case 1:
							v139 = int32(15937866)
							v141 = v139
							v142 = int32(9)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v142
							v144 = v141
						case 2, 5:
							v144 = v114
						case 3:
							v139 = int32(15937830)
							v141 = v139
							v142 = int32(9)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v142
							v144 = v141
						case 4:
							v139 = int32(15937857)
							v141 = v139
							v142 = int32(9)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v142
							v144 = v141
						case 6:
							v139 = int32(15937821)
							v141 = v139
							v142 = int32(9)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v142
							v144 = v141
						case 7:
							v139 = int32(15937848)
							v141 = v139
							v142 = int32(9)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v142
							v144 = v141
						default:
							if v113 == int32(55217117) {
								v141 = int32(15937808)
								v142 = int32(8)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v142
								v144 = v141
							} else {
								if v113 != int32(2097410353) {
									v144 = v114
								} else {
									v141 = int32(15937816)
									v142 = int32(5)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v142
									v144 = v141
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 4))) = v144
						if v112 == v105 {
							if v111 != 0 {
								base.MemoryCopy(m, v13, v112, v111)
							} else {
							}
							v148 = v13
						} else {
							v148 = v112
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 172, 4))) = v111
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 168, 4))) = v148
						v151 = int32(0)
						v158 = F_SizeASN_Items(m, int32(15938624), v13+int32(80), int32(5), v13+int32(76))
						mBase = m.M
						if v158 == v151 {
							v165 = F_SetASN_Items(m, int32(15938624), v13+int32(80), int32(5), v105)
							mBase = m.M
							v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
							v167 = v166
						} else {
							v167 = v151
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(3)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v167
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = int32(1024)
						v184 = int32(1024)
						v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v188 = F_wc_RsaSSL_Sign(m, v185, v186, l3, v184, l4, l7)
						mBase = m.M
						v189 = m.ExcPending
						if v189 != 0 {
							return int32(0)
						} else {
							if v188 <= int32(0) {
								v221 = v184
								v222 = v188
								if v222 != 0 {
									v224 = v222
								} else {
									v224 = v221
								}
								v228 = v224
								if l4 == int32(0) {
									v246 = v228
									v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v248 != 0 {
										F_wolfSSL_Free(m, v248)
										mBase = m.M
										v250 = m.ExcPending
										if v250 != 0 {
											return int32(0)
										} else {
											v251 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
											v262 = v246
											m.G0 = v13 + int32(192)
											return v262
										}
									} else {
										v251 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
										v262 = v246
										m.G0 = v13 + int32(192)
										return v262
									}
								} else {
									v235 = v228
									v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									if v237 != 0 {
										F_wolfSSL_Free(m, v237)
										mBase = m.M
										v239 = m.ExcPending
										if v239 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
											v246 = v235
											v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											if v248 != 0 {
												F_wolfSSL_Free(m, v248)
												mBase = m.M
												v250 = m.ExcPending
												if v250 != 0 {
													return int32(0)
												} else {
													v251 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
													v262 = v246
													m.G0 = v13 + int32(192)
													return v262
												}
											} else {
												v251 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
												v262 = v246
												m.G0 = v13 + int32(192)
												return v262
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
										v246 = v235
										v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if v248 != 0 {
											F_wolfSSL_Free(m, v248)
											mBase = m.M
											v250 = m.ExcPending
											if v250 != 0 {
												return int32(0)
											} else {
												v251 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
												v262 = v246
												m.G0 = v13 + int32(192)
												return v262
											}
										} else {
											v251 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
											v262 = v246
											m.G0 = v13 + int32(192)
											return v262
										}
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = v188
								v235 = v188
								v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v237 != 0 {
									F_wolfSSL_Free(m, v237)
									mBase = m.M
									v239 = m.ExcPending
									if v239 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
										v246 = v235
										v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if v248 != 0 {
											F_wolfSSL_Free(m, v248)
											mBase = m.M
											v250 = m.ExcPending
											if v250 != 0 {
												return int32(0)
											} else {
												v251 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
												v262 = v246
												m.G0 = v13 + int32(192)
												return v262
											}
										} else {
											v251 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
											v262 = v246
											m.G0 = v13 + int32(192)
											return v262
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
									v246 = v235
									v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v248 != 0 {
										F_wolfSSL_Free(m, v248)
										mBase = m.M
										v250 = m.ExcPending
										if v250 != 0 {
											return int32(0)
										} else {
											v251 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
											v262 = v246
											m.G0 = v13 + int32(192)
											return v262
										}
									} else {
										v251 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
										v262 = v246
										m.G0 = v13 + int32(192)
										return v262
									}
								}
							}
						}
					}
				}
			}
		case 3:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(3)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = int32(1024)
			if l4 == int32(0) {
				if l5 == int32(0) {
					v246 = int32(-133)
					v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v248 != 0 {
						F_wolfSSL_Free(m, v248)
						mBase = m.M
						v250 = m.ExcPending
						if v250 != 0 {
							return int32(0)
						} else {
							v251 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
							v262 = v246
							m.G0 = v13 + int32(192)
							return v262
						}
					} else {
						v251 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
						v262 = v246
						m.G0 = v13 + int32(192)
						return v262
					}
				} else {
					v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v216 = F_wc_ecc_sign_hash(m, v212, v213, l3, v13+int32(80), l7, l5)
					mBase = m.M
					v217 = m.ExcPending
					if v217 != 0 {
						return int32(0)
					} else {
						v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4)))
						v221 = v218
						v222 = v216
						if v222 != 0 {
							v224 = v222
						} else {
							v224 = v221
						}
						v228 = v224
						if l4 == int32(0) {
							v246 = v228
							v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v248 != 0 {
								F_wolfSSL_Free(m, v248)
								mBase = m.M
								v250 = m.ExcPending
								if v250 != 0 {
									return int32(0)
								} else {
									v251 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
									v262 = v246
									m.G0 = v13 + int32(192)
									return v262
								}
							} else {
								v251 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
								v262 = v246
								m.G0 = v13 + int32(192)
								return v262
							}
						} else {
							v235 = v228
							v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v237 != 0 {
								F_wolfSSL_Free(m, v237)
								mBase = m.M
								v239 = m.ExcPending
								if v239 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
									v246 = v235
									v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v248 != 0 {
										F_wolfSSL_Free(m, v248)
										mBase = m.M
										v250 = m.ExcPending
										if v250 != 0 {
											return int32(0)
										} else {
											v251 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
											v262 = v246
											m.G0 = v13 + int32(192)
											return v262
										}
									} else {
										v251 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
										v262 = v246
										m.G0 = v13 + int32(192)
										return v262
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
								v246 = v235
								v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if v248 != 0 {
									F_wolfSSL_Free(m, v248)
									mBase = m.M
									v250 = m.ExcPending
									if v250 != 0 {
										return int32(0)
									} else {
										v251 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
										v262 = v246
										m.G0 = v13 + int32(192)
										return v262
									}
								} else {
									v251 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
									v262 = v246
									m.G0 = v13 + int32(192)
									return v262
								}
							}
						}
					}
				}
			} else {
				v184 = int32(1024)
				v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v188 = F_wc_RsaSSL_Sign(m, v185, v186, l3, v184, l4, l7)
				mBase = m.M
				v189 = m.ExcPending
				if v189 != 0 {
					return int32(0)
				} else {
					if v188 <= int32(0) {
						v221 = v184
						v222 = v188
						if v222 != 0 {
							v224 = v222
						} else {
							v224 = v221
						}
						v228 = v224
						if l4 == int32(0) {
							v246 = v228
							v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v248 != 0 {
								F_wolfSSL_Free(m, v248)
								mBase = m.M
								v250 = m.ExcPending
								if v250 != 0 {
									return int32(0)
								} else {
									v251 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
									v262 = v246
									m.G0 = v13 + int32(192)
									return v262
								}
							} else {
								v251 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
								v262 = v246
								m.G0 = v13 + int32(192)
								return v262
							}
						} else {
							v235 = v228
							v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v237 != 0 {
								F_wolfSSL_Free(m, v237)
								mBase = m.M
								v239 = m.ExcPending
								if v239 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
									v246 = v235
									v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v248 != 0 {
										F_wolfSSL_Free(m, v248)
										mBase = m.M
										v250 = m.ExcPending
										if v250 != 0 {
											return int32(0)
										} else {
											v251 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
											v262 = v246
											m.G0 = v13 + int32(192)
											return v262
										}
									} else {
										v251 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
										v262 = v246
										m.G0 = v13 + int32(192)
										return v262
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
								v246 = v235
								v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if v248 != 0 {
									F_wolfSSL_Free(m, v248)
									mBase = m.M
									v250 = m.ExcPending
									if v250 != 0 {
										return int32(0)
									} else {
										v251 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
										v262 = v246
										m.G0 = v13 + int32(192)
										return v262
									}
								} else {
									v251 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
									v262 = v246
									m.G0 = v13 + int32(192)
									return v262
								}
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = v188
						v235 = v188
						v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v237 != 0 {
							F_wolfSSL_Free(m, v237)
							mBase = m.M
							v239 = m.ExcPending
							if v239 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
								v246 = v235
								v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if v248 != 0 {
									F_wolfSSL_Free(m, v248)
									mBase = m.M
									v250 = m.ExcPending
									if v250 != 0 {
										return int32(0)
									} else {
										v251 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
										v262 = v246
										m.G0 = v13 + int32(192)
										return v262
									}
								} else {
									v251 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
									v262 = v246
									m.G0 = v13 + int32(192)
									return v262
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
							v246 = v235
							v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v248 != 0 {
								F_wolfSSL_Free(m, v248)
								mBase = m.M
								v250 = m.ExcPending
								if v250 != 0 {
									return int32(0)
								} else {
									v251 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
									v262 = v246
									m.G0 = v13 + int32(192)
									return v262
								}
							} else {
								v251 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
								v262 = v246
								m.G0 = v13 + int32(192)
								return v262
							}
						}
					}
				}
			}
		default:
			v228 = int32(0)
			if l4 == int32(0) {
				v246 = v228
				v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v248 != 0 {
					F_wolfSSL_Free(m, v248)
					mBase = m.M
					v250 = m.ExcPending
					if v250 != 0 {
						return int32(0)
					} else {
						v251 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
						v262 = v246
						m.G0 = v13 + int32(192)
						return v262
					}
				} else {
					v251 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
					v262 = v246
					m.G0 = v13 + int32(192)
					return v262
				}
			} else {
				v235 = v228
				v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v237 != 0 {
					F_wolfSSL_Free(m, v237)
					mBase = m.M
					v239 = m.ExcPending
					if v239 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
						v246 = v235
						v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v248 != 0 {
							F_wolfSSL_Free(m, v248)
							mBase = m.M
							v250 = m.ExcPending
							if v250 != 0 {
								return int32(0)
							} else {
								v251 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
								v262 = v246
								m.G0 = v13 + int32(192)
								return v262
							}
						} else {
							v251 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
							v262 = v246
							m.G0 = v13 + int32(192)
							return v262
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
					v246 = v235
					v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v248 != 0 {
						F_wolfSSL_Free(m, v248)
						mBase = m.M
						v250 = m.ExcPending
						if v250 != 0 {
							return int32(0)
						} else {
							v251 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
							v262 = v246
							m.G0 = v13 + int32(192)
							return v262
						}
					} else {
						v251 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v251
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
						v262 = v246
						m.G0 = v13 + int32(192)
						return v262
					}
				}
			}
		}
	} else {
		if l6 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = int32(1024)
			v198 = int32(0)
			v200 = F_wc_ed25519_sign_msg_ex(m, l1, l2, l3, v13+int32(80), l6, int32(255), v198, v198)
			mBase = m.M
			v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4)))
			if v200 != 0 {
				v202 = v200
			} else {
				v202 = v201
			}
			if v202 != int32(-1) {
				v262 = v202
			} else {
				v262 = int32(-133)
			}
		} else {
			v262 = int32(-133)
		}
		m.G0 = v13 + int32(192)
		return v262
	}
}
func F_MatchUriNameConstraint(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v134 int32
	_ = v134
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	v5 = int32(0)
	if l0 == v5 {
		v232 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v232
L2:
	;
	if l1 <= int32(0) {
		v232 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v232 = v5
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l3 <= int32(0) {
		v232 = v5
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if base.Ui32(l1) < base.Ui32(int32(3)) {
		v232 = v5
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v21 = l0 + l1
	v30 = v5
	goto L8
L7:
	;
	v57 = v36 + int32(3)
	if base.Ui32(v21) <= base.Ui32(v57) {
		goto L15
	} else {
		goto L16
	}
L8:
	;
	v36 = l0 + v30
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	if v37 != int32(58) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	return int32(0)
L10:
	;
	v51 = v30 + int32(1)
	if base.Ui32(l0+v51) < base.Ui32(v21-int32(2)) {
		v30 = v51
		goto L8
	} else {
		goto L14
	}
L11:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(1))), 0, 1))))
	if v42 != int32(47) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(2))), 0, 1))))
	if v47 == int32(47) {
		goto L7
	} else {
		goto L13
	}
L13:
	;
	goto L10
L14:
	;
	goto L9
L15:
	;
	return int32(0)
L16:
	;
	goto L17
L17:
	;
	v68 = v36 + int32(4)
	v71 = l1 - int32(3) - v30
	goto L19
L18:
	;
	if base.Ui32(v21) <= base.Ui32(v86) {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68-int32(1))), 0, 1))))
	switch v76 - int32(35) {
	case 0, 12, 28:
		v86 = v57
		goto L18
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		goto L22
	case 29:
		goto L21
	default:
		goto L23
	}
L20:
	;
	v86 = v68
	goto L18
L21:
	;
	goto L20
L22:
	;
	v81 = int32(1)
	v84 = v71 - v81
	if v84 != 0 {
		v68 = v68 + v81
		v71 = v84
		goto L19
	} else {
		goto L25
	}
L23:
	;
	if v76 == int32(91) {
		v86 = v57
		goto L18
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	v86 = v57
	goto L18
L26:
	;
	return int32(0)
L27:
	;
	goto L28
L28:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if v91 != int32(91) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v152 <= int32(0) {
		goto L50
	} else {
		goto L51
	}
L30:
	;
	v100 = int32(0)
	goto L34
L31:
	;
	goto L32
L32:
	;
	v125 = v86 + int32(1)
	if base.Ui32(v21) <= base.Ui32(v125) {
		goto L41
	} else {
		goto L42
	}
L33:
	;
	v152 = v122 - v86
	v158 = v86
	goto L29
L34:
	;
	v106 = v100 + v86
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
	v109 = v107 - int32(35)
	if int32(1)<<(uint(v109)%32)&int32(276828161) != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v122 = v21
	goto L33
L36:
	;
	v117 = base.B2i32(base.Ui32(v109) <= base.Ui32(int32(28)))
	goto L38
L37:
	;
	v117 = int32(0)
	goto L38
L38:
	;
	if v117 != 0 {
		v122 = v106
		goto L33
	} else {
		goto L39
	}
L39:
	;
	v119 = v100 + int32(1)
	if v21-v86 != v119 {
		v100 = v119
		goto L34
	} else {
		goto L40
	}
L40:
	;
	goto L35
L41:
	;
	return int32(0)
L42:
	;
	goto L43
L43:
	;
	v134 = int32(0)
	goto L44
L44:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v125)), 0, 1))))
	if v145 == int32(93) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v232 = int32(0)
	goto L1
L46:
	;
	v152 = v134
	v158 = v125
	goto L29
L47:
	;
	goto L48
L48:
	;
	v150 = v134 + int32(1)
	if l0+l1+(v86^int32(-1)) != v150 {
		v134 = v150
		goto L44
	} else {
		goto L49
	}
L49:
	;
	goto L45
L50:
	;
	return int32(0)
L51:
	;
	goto L52
L52:
	;
	if base.Ui32(v152) < base.Ui32(l3) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	return int32(0)
L54:
	;
	goto L55
L55:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	if v169 == int32(46) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	return int32(0)
L57:
	;
	goto L58
L58:
	;
	v174 = v152 - l3
	if v152 == l3 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v190 = v174 + v158
	v192 = l2
	v195 = l3 + int32(1)
	goto L63
L60:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v176 == int32(46) {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+v158-int32(1))), 0, 1))))
	if v182 == int32(46) {
		goto L59
	} else {
		goto L62
	}
L62:
	;
	return int32(0)
L63:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
	if base.Ui32(v200-int32(65)) < base.Ui32(int32(26)) {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	v232 = v219
	goto L1
L65:
	;
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
	if base.Ui32(v208-int32(65)) < base.Ui32(int32(26)) {
		goto L70
	} else {
		goto L71
	}
L66:
	;
	v207 = v200 | int32(32)
	goto L68
L67:
	;
	v207 = v200
	goto L68
L68:
	;
	goto L65
L69:
	;
	if v207 != v215 {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	v215 = v208 | int32(32)
	goto L72
L71:
	;
	v215 = v208
	goto L72
L72:
	;
	goto L69
L73:
	;
	return int32(0)
L74:
	;
	goto L75
L75:
	;
	v219 = int32(1)
	v225 = v195 - v219
	if v219 < v225 {
		v190 = v190 + v219
		v192 = v192 + v219
		v195 = v225
		goto L63
	} else {
		goto L76
	}
L76:
	;
	goto L64
}
func F_mariamem_init_mark(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int64
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int64
	_ = v65
	var v66 int64
	_ = v66
	var v67 int64
	_ = v67
	var v71 int64
	_ = v71
	var v76 int32
	_ = v76
	var v81 int64
	_ = v81
	var v82 int64
	_ = v82
	var v86 int64
	_ = v86
	var v88 int64
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int64
	_ = v110
	var v111 int64
	_ = v111
	var v112 int64
	_ = v112
	var v116 int64
	_ = v116
	var v121 int32
	_ = v121
	var v129 int64
	_ = v129
	var v130 int64
	_ = v130
	var v134 int64
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int64
	_ = v155
	var v156 int64
	_ = v156
	var v157 int64
	_ = v157
	var v161 int64
	_ = v161
	var v166 int32
	_ = v166
	var v174 int64
	_ = v174
	var v175 int64
	_ = v175
	var v179 int64
	_ = v179
	var v187 int32
	_ = v187
	var v188 int64
	_ = v188
	var v192 int64
	_ = v192
	var v196 int64
	_ = v196
	var v200 int64
	_ = v200
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v208 int64
	_ = v208
	var v210, v210__h uint64
	_, _ = v210, v210__h
	var v216 int32
	_ = v216
	var v220 int64
	_ = v220
	var v221, v221__h uint64
	_, _ = v221, v221__h
	var v222 int32
	_ = v222
	var v228 int64
	_ = v228
	var v231 int64
	_ = v231
	var v234 int64
	_ = v234
	var v237 int64
	_ = v237
	var v241 int64
	_ = v241
	var v244 int32
	_ = v244
	var v245, v245__h uint64
	_, _ = v245, v245__h
	var v250, v250__h uint64
	_, _ = v250, v250__h
	var v255, v255__h uint64
	_, _ = v255, v255__h
	var v260, v260__h uint64
	_, _ = v260, v260__h
	var v261, v261__h uint64
	_, _ = v261, v261__h
	var v265 int32
	_ = v265
	var v273 int64
	_ = v273
	var v274, v274__h uint64
	_, _ = v274, v274__h
	var v275 int32
	_ = v275
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int64
	_ = v287
	var v288, v288__h uint64
	_, _ = v288, v288__h
	var v293 int64
	_ = v293
	var v294 int64
	_ = v294
	var v298, v298__h uint64
	_, _ = v298, v298__h
	var v299, v299__h uint64
	_, _ = v299, v299__h
	var v303 int32
	_ = v303
	var v308 int64
	_ = v308
	var v309, v309__h uint64
	_, _ = v309, v309__h
	var v317 int32
	_ = v317
	var v319 int64
	_ = v319
	var v334 int32
	_ = v334
	v2 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v16 != 0 {
		v17 = m.G1
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v20 = F___pthread_mutex_lock(m, int32(18771932))
		mBase = m.M
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771956, 0, 4)))
		if v22 <= int32(255) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771956, 0, 4))) = v22 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = l0
			v33 = v22*int32(224) + int32(18771968)
			v36 = F_snprintf(m, v33, int32(128), int32(8519065), v13)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return
			} else {
				if int32(128) <= v36 {
					v40 = int32(18829312)
					v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18829312, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18829312, 0, 8))) = v42 + int64(1)
				} else {
				}
				v47 = int32(16)
				v48 = v13 + v47
				v52 = m.G0
				v54 = v52 - v47
				m.G0 = v54
				v59 = F___wasi_clock_time_get(m, int32(1), int64(1), v54+int32(8))
				mBase = m.M
				if v59 != 0 {
					v60 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v59
					v76 = int32(-1)
				} else {
					v63 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4))) = v63
					v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 8)))
					v66 = int64(1000000000)
					v67 = base.I64_div_u_s(v65, v66)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8))) = v67
					v71 = v65 - v67*v66
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4))) = uint32(v71)
					v76 = v63
				}
				m.G0 = v54 + int32(16)
				v81 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))))
				v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8)))
				if v76 != 0 {
					v86 = int64(0)
				} else {
					v86 = v81 + v82*int64(1000000000)
				}
				v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18829320, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 128, 8))) = v86 - v88
				v92 = int32(16)
				v93 = v13 + v92
				v97 = m.G0
				v99 = v97 - v92
				m.G0 = v99
				v104 = F___wasi_clock_time_get(m, int32(2), int64(1), v99+int32(8))
				mBase = m.M
				if v104 != 0 {
					v105 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = v104
					v121 = int32(-1)
				} else {
					v108 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4))) = v108
					v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 8)))
					v111 = int64(1000000000)
					v112 = base.I64_div_u_s(v110, v111)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 8))) = v112
					v116 = v110 - v112*v111
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4))) = uint32(v116)
					v121 = v108
				}
				m.G0 = v99 + int32(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 216, 4))) = base.B2i32(v121 == int32(0))
				v129 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))))
				v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8)))
				if v121 != 0 {
					v134 = int64(0)
				} else {
					v134 = v129 + v130*int64(1000000000)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 136, 8))) = v134
				v137 = int32(16)
				v138 = v13 + v137
				v142 = m.G0
				v144 = v142 - v137
				m.G0 = v144
				v149 = F___wasi_clock_time_get(m, int32(3), int64(1), v144+int32(8))
				mBase = m.M
				if v149 != 0 {
					v150 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4))) = v149
					v166 = int32(-1)
				} else {
					v153 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 4))) = v153
					v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 8)))
					v156 = int64(1000000000)
					v157 = base.I64_div_u_s(v155, v156)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 8))) = v157
					v161 = v155 - v157*v156
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 4))) = uint32(v161)
					v166 = v153
				}
				m.G0 = v144 + int32(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 220, 4))) = base.B2i32(v166 == int32(0))
				v174 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))))
				v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8)))
				if v166 != 0 {
					v179 = int64(0)
				} else {
					v179 = v174 + v175*int64(1000000000)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 144, 8))) = v179
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 152, 8))) = base.I64_extend_i32_u(base.MemorySize(m)) << (uint(int64(16)) % 64)
				v187 = int32(0)
				v188 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18829328), int32(0), 8)))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 200, 8))) = v188
				v192 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18829336), int32(0), 8)))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 208, 8))) = v192
				v196 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18829344), int32(0), 8)))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 160, 8))) = v196
				v200 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18829352), int32(0), 8)))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 168, 8))) = v200
				v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18829360, 0, 4)))
				if v203 <= v187 {
				} else {
					v207 = v203 & int32(3)
					v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 192, 8)))
					v210, v210__h = base.Simd_p_v128_load(m, v33, int32(176))
					if base.Ui32(int32(4)) <= base.Ui32(v203) {
						v216 = int32(18829376)
						v220 = v208
						v221, v221__h = v210, v210__h
						v222 = v2
						for {
							v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+int32(1736))), 0, 8)))
							v231 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+int32(1296))), 0, 8)))
							v234 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+int32(856))), 0, 8)))
							v237 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+int32(416))), 0, 8)))
							v241 = v228 + (v231 + (v234 + (v220 + v237)))
							v244 = int32(0)
							v261, v261__h = base.Simd_p_fx349(m, v216, v221, v221__h)
							v265 = v222 + int32(4)
							if v203&int32(2147483644) != v265 {
								v216 = v216 + int32(1760)
								v220 = v241
								v221, v221__h = v261, v261__h
								v222 = v265
								continue
							} else {
								break
							}
							break
						}
						if v207 == int32(0) {
							v308 = v241
							v309, v309__h = v261, v261__h
						} else {
							v273 = v241
							v274, v274__h = v261, v261__h
							v275 = v265
							v283 = v275*int32(440) + int32(18829792)
							v286 = v207
							v287 = v273
							v288, v288__h = v274, v274__h
							for {
								v293 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 8)))
								v294 = v287 + v293
								v298, v298__h, v299, v299__h = base.Simd_p_fx350(m, v283-int32(32), v288, v288__h)
								v303 = v286 - int32(1)
								if v303 != 0 {
									v283 = v283 + int32(440)
									v286 = v303
									v287 = v294
									v288, v288__h = v299, v299__h
									continue
								} else {
									break
								}
								break
							}
							v308 = v294
							v309, v309__h = v299, v299__h
						}
					} else {
						v273 = v208
						v274, v274__h = v210, v210__h
						v275 = v2
						v283 = v275*int32(440) + int32(18829792)
						v286 = v207
						v287 = v273
						v288, v288__h = v274, v274__h
						for {
							v293 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 8)))
							v294 = v287 + v293
							v298, v298__h, v299, v299__h = base.Simd_p_fx350(m, v283-int32(32), v288, v288__h)
							v303 = v286 - int32(1)
							if v303 != 0 {
								v283 = v283 + int32(440)
								v286 = v303
								v287 = v294
								v288, v288__h = v299, v299__h
								continue
							} else {
								break
							}
							break
						}
						v308 = v294
						v309, v309__h = v299, v299__h
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 192, 8))) = v308
					base.Simd_p_v128_store(m, v33, int32(176), v309, v309__h)
				}
				v334 = F___pthread_mutex_unlock(m, int32(18771932))
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v18
				m.G0 = v13 + int32(32)
				return
			}
		} else {
			v317 = int32(18829312)
			v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18829312, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18829312, 0, 8))) = v319 + int64(1)
			v334 = F___pthread_mutex_unlock(m, int32(18771932))
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v18
			m.G0 = v13 + int32(32)
			return
		}
	} else {
		m.G0 = v13 + int32(32)
		return
	}
}
func F_mariamem_init_plugin_mark(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int64
	_ = v26
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	v4 = m.G0
	v6 = v4 - int32(144)
	m.G0 = v6
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v9 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = l0
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = l1
		v12 = m.G1
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v18 = F_snprintf(m, v6+int32(16), int32(128), int32(8506001), v6)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			if int32(128) <= v18 {
				v22 = int32(18771932)
				v23 = F___pthread_mutex_lock(m, v22)
				mBase = m.M
				v24 = int32(18829312)
				v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18829312, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18829312, 0, 8))) = v26 + int64(1)
				v31 = F___pthread_mutex_unlock(m, v22)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v13
				m.G0 = v6 + int32(144)
				return
			} else {
				F_mariamem_init_mark(m, v6+int32(16))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v13
					m.G0 = v6 + int32(144)
					return
				}
			}
		}
	} else {
		m.G0 = v6 + int32(144)
		return
	}
}
func F_mark_changed(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v4 != 0 {
		v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		if v5 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 100, 4))) = l2
			v9 = int32(0)
		} else {
			v9 = int32(1)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 96, 4))) = v9
	} else {
	}
	return int32(0)
}
func F_mbsrtowcs(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v351 int32
	_ = v351
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v395 int32
	_ = v395
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v426 int32
	_ = v426
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v442 int32
	_ = v442
	var v451 int32
	_ = v451
	v5 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if l3 == v5 {
		v21 = v5
		goto L11
	} else {
		goto L12
	}
L1:
	;
	return int32(-1)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v451
	goto L1
L3:
	;
	v442 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4))) = int32(25)
	if v432 == int32(0) {
		goto L1
	} else {
		goto L95
	}
L4:
	;
	if v420&int32(255) != 0 {
		v432 = v414
		v436 = v418
		goto L3
	} else {
		goto L91
	}
L5:
	;
	v412 = v405 - int32(1)
	if v407 != 0 {
		v432 = v401
		v436 = v412
		goto L3
	} else {
		goto L90
	}
L6:
	;
	v205 = l0
	v208 = l2
	v209 = v11
	v210 = v203
	v211 = v204
	goto L59
L7:
	;
	v82 = l2
	v83 = v11
	v84 = v78
	v85 = v77
	goto L31
L8:
	;
	v77 = v21
	v78 = int32(1)
	goto L7
L9:
	;
	v77 = v14
	v78 = int32(0)
	goto L7
L10:
	;
	v203 = int32(1)
	v204 = v14
	goto L6
L11:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
	if v23 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L12:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v14 == int32(0) {
		v21 = v14
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if l0 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	goto L9
L15:
	;
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	goto L10
L17:
	;
	v72 = F_strlen(m, v11)
	mBase = m.M
	return v72
L18:
	;
	if l0 == int32(0) {
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	if l0 == int32(0) {
		goto L8
	} else {
		goto L30
	}
L21:
	;
	if l2 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v65 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v65
	return v35
L23:
	;
	v29 = l0
	v35 = int32(0)
	goto L26
L24:
	;
	v62 = v11
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v62
	return l2
L26:
	;
	v40 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v35)), 0, 1))))
	if v40 == int32(0) {
		goto L22
	} else {
		goto L28
	}
L27:
	;
	v62 = v11 + v49
	goto L25
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v40 & int32(57343)
	v49 = v35 + int32(1)
	if l2 != v49 {
		v29 = v29 + int32(4)
		v35 = v49
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v203 = v5
	v204 = v21
	goto L6
L31:
	;
	if v84 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	v93 = int32(base.Ui32(v91) >> (uint(int32(3)) % 32))
	if base.Ui32(int32(7)) < base.Ui32(v93-int32(16)|(v85>>(uint(int32(26))%32)+v93)) {
		v401 = l0
		v404 = v82
		v405 = v83
		v407 = v85
		goto L5
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v134 = v82
	v135 = v83
	goto L46
L36:
	;
	v103 = v83 + int32(1)
	if v85&int32(33554432) == int32(0) {
		v127 = v103
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v128 = int32(1)
	v82 = v82 - v128
	v83 = v127
	v84 = v128
	goto L31
L38:
	;
	v108 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
	if int32(-64) <= v108 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v432 = l0
	v436 = v83 - int32(1)
	goto L3
L40:
	;
	goto L41
L41:
	;
	v114 = v83 + int32(2)
	if v85&int32(524288) == int32(0) {
		v127 = v114
		goto L37
	} else {
		goto L42
	}
L42:
	;
	v119 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	if int32(-64) <= v119 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v432 = l0
	v436 = v83 - int32(1)
	goto L3
L44:
	;
	goto L45
L45:
	;
	v127 = v83 + int32(3)
	goto L37
L46:
	;
	v141 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	if v141 <= int32(0) {
		v177 = v134
		v178 = v135
		v180 = v141
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v194 = v180&int32(255) - int32(194)
	if base.Ui32(int32(50)) < base.Ui32(v194) {
		v414 = l0
		v417 = v177
		v418 = v178
		v420 = v180
		goto L4
	} else {
		goto L58
	}
L48:
	;
	if int32(0) < base.I32_extend8_s(v180) {
		goto L55
	} else {
		goto L56
	}
L49:
	;
	if v135&int32(3) != 0 {
		v177 = v134
		v178 = v135
		v180 = v141
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	if (v146-int32(16843009)|v146)&int32(-2139062144) != 0 {
		v177 = v134
		v178 = v135
		v180 = v146
		goto L48
	} else {
		goto L51
	}
L51:
	;
	v155 = v134
	v156 = v135
	goto L52
L52:
	;
	v162 = int32(4)
	v163 = v155 - v162
	v165 = v156 + v162
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	if (v166-int32(16843009)|v166)&int32(-2139062144) == int32(0) {
		v155 = v163
		v156 = v165
		goto L52
	} else {
		goto L54
	}
L53:
	;
	v177 = v163
	v178 = v165
	v180 = v166
	goto L48
L54:
	;
	goto L53
L55:
	;
	v187 = int32(1)
	v134 = v177 - v187
	v135 = v178 + v187
	goto L46
L56:
	;
	goto L57
L57:
	;
	goto L47
L58:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194<<(uint(int32(2))%32))), 8960560, 4)))
	v82 = v177
	v83 = v178 + int32(1)
	v84 = int32(0)
	v85 = v201
	goto L31
L59:
	;
	if v210 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	if v208 != 0 {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	goto L63
L63:
	;
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 1))))
	v341 = int32(base.Ui32(v339) >> (uint(int32(3)) % 32))
	if base.Ui32(int32(7)) < base.Ui32(v341-int32(16)|(v341+v211>>(uint(int32(26))%32))) {
		v401 = v205
		v404 = v208
		v405 = v209
		v407 = v211
		goto L5
	} else {
		goto L82
	}
L64:
	;
	v330 = v324 - int32(194)
	if base.Ui32(int32(50)) < base.Ui32(v330) {
		v414 = v319
		v417 = v322
		v418 = v323
		v420 = v325
		goto L4
	} else {
		goto L81
	}
L65:
	;
	v217 = v205
	v220 = v208
	v221 = v209
	goto L68
L66:
	;
	v311 = v209
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v311
	return l2
L68:
	;
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))))
	v228 = base.I32_extend8_s(v227)
	if v228 <= int32(0) {
		v319 = v217
		v322 = v220
		v323 = v221
		v324 = v227
		v325 = v228
		goto L64
	} else {
		goto L70
	}
L69:
	;
	v311 = v304
	goto L67
L70:
	;
	if base.Ui32(v220) < base.Ui32(int32(5)) {
		v290 = v217
		v293 = v220
		v294 = v221
		v295 = v227
		goto L71
	} else {
		goto L72
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4))) = v295
	v303 = int32(1)
	v304 = v294 + v303
	v306 = v293 - v303
	if v306 != 0 {
		v217 = v290 + int32(4)
		v220 = v306
		v221 = v304
		goto L68
	} else {
		goto L80
	}
L72:
	;
	if v221&int32(3) != 0 {
		v290 = v217
		v293 = v220
		v294 = v221
		v295 = v227
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v235 = v217
	v238 = v220
	v239 = v221
	goto L75
L74:
	;
	v286 = v284 & int32(255)
	if base.I32_extend8_s(v284) <= int32(0) {
		v319 = v281
		v322 = v282
		v323 = v283
		v324 = v286
		v325 = v284
		goto L64
	} else {
		goto L79
	}
L75:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	if (v245-int32(16843009)|v245)&int32(-2139062144) != 0 {
		v281 = v235
		v282 = v238
		v283 = v239
		v284 = v245
		goto L74
	} else {
		goto L77
	}
L76:
	;
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 1))))
	v281 = v273
	v282 = v277
	v283 = v275
	v284 = v280
	goto L74
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4))) = v245 & int32(255)
	v254 = int32(4)
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(1))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235+v254)), 0, 4))) = v258
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(2))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235+int32(8))), 0, 4))) = v264
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(3))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235+int32(12))), 0, 4))) = v270
	v273 = v235 + int32(16)
	v275 = v239 + v254
	v277 = v238 - v254
	if base.Ui32(v254) < base.Ui32(v277) {
		v235 = v273
		v238 = v277
		v239 = v275
		goto L75
	} else {
		goto L78
	}
L78:
	;
	goto L76
L79:
	;
	v290 = v281
	v293 = v282
	v294 = v283
	v295 = v286
	goto L71
L80:
	;
	goto L69
L81:
	;
	v333 = int32(1)
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330<<(uint(int32(2))%32))), 8960560, 4)))
	v205 = v319
	v208 = v322
	v209 = v323 + v333
	v210 = v333
	v211 = v337
	goto L59
L82:
	;
	v351 = v209 + int32(1)
	v356 = v339 - int32(128) | v211<<(uint(int32(6))%32)
	if int32(0) <= v356 {
		v381 = v356
		v385 = v351
		goto L85
	} else {
		goto L86
	}
L83:
	;
	v205 = v205 + int32(4)
	v208 = v208 - int32(1)
	v209 = v385
	v210 = int32(0)
	goto L59
L84:
	;
	v395 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4))) = int32(25)
	v451 = v209 - int32(1)
	goto L2
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v381
	goto L83
L86:
	;
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
	v361 = v359 - int32(128)
	if base.Ui32(int32(63)) < base.Ui32(v361) {
		goto L84
	} else {
		goto L87
	}
L87:
	;
	v365 = v209 + int32(2)
	v367 = v356 << (uint(int32(6)) % 32)
	v368 = v361 | v367
	if int32(0) <= v367 {
		v381 = v368
		v385 = v365
		goto L85
	} else {
		goto L88
	}
L88:
	;
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 1))))
	v373 = v371 - int32(128)
	if base.Ui32(int32(63)) < base.Ui32(v373) {
		goto L84
	} else {
		goto L89
	}
L89:
	;
	v381 = v373 | v368<<(uint(int32(6))%32)
	v385 = v209 + int32(3)
	goto L85
L90:
	;
	v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))))
	v414 = v401
	v417 = v404
	v418 = v412
	v420 = v413
	goto L4
L91:
	;
	if v414 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v426 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v426
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4))) = v426
	goto L94
L93:
	;
	goto L94
L94:
	;
	return l2 - v417
L95:
	;
	v451 = v436
	goto L2
}
func F_mem_root_dynamic_array_reset(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v5 = v3 * v4
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		base.MemoryFill(m, v6, int32(0), v5)
	} else {
	}
	return
}
func F_memcmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	v4 = int32(0)
	if l2 == v4 {
		v28 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v28
L2:
	;
	v9 = l0
	v10 = l1
	v11 = l2
	goto L3
L3:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
	if v15 == v16 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v28 = v15 - v16
	goto L1
L5:
	;
	v18 = int32(1)
	v23 = v11 - v18
	if v23 != 0 {
		v9 = v9 + v18
		v10 = v10 + v18
		v11 = v23
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	v28 = v4
	goto L1
}
func F_merge_many_buff_2(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int64
	_ = v98
	var v105 int32
	_ = v105
	var __phi105 int32
	_ = __phi105
	var v108 int32
	_ = v108
	var __phi108 int32
	_ = __phi108
	var v109 int32
	_ = v109
	var __phi109 int32
	_ = __phi109
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v233 int32
	_ = v233
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v256 int32
	_ = v256
	v7 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(160)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if base.Ui32(v22) < base.Ui32(int32(31)) {
		v256 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v20 + int32(160)
	return v256
L2:
	;
	v25 = int32(1)
	v27 = F_my_b_flush_io_cache(m, l5, v25)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v27 != 0 {
		v256 = v25
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 612, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 36, 4)))
	if v35 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 88, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 100852, 4)))
	v66 = F_open_cached_file(m, v20, v60, int32(8724403), int32(524288), v65)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L3
	} else {
		goto L13
	}
L7:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v60 = v39
	goto L6
L8:
	;
	goto L9
L9:
	;
	v41 = v31 + int32(40)
	v42 = F___pthread_mutex_lock(m, v41)
	mBase = m.M
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v44<<(uint(int32(2))%32))), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 36, 4)))
	if v44 != v52 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v54 = v44 + int32(1)
	goto L12
L11:
	;
	v54 = int32(0)
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4))) = v54
	v56 = F___pthread_mutex_unlock(m, v41)
	mBase = m.M
	v60 = v48
	goto L6
L13:
	;
	if v66 != 0 {
		v256 = v25
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if base.Ui32(v68) < base.Ui32(int32(31)) {
		v233 = v20
		goto L15
	} else {
		goto L16
	}
L15:
	;
	F_close_cached_file(m, v233)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L3
	} else {
		goto L52
	}
L16:
	;
	v78 = v68
	v79 = int32(1)
	goto L17
L17:
	;
	v90 = v78 - int32(21)
	v92 = base.I32_div_u_s(v90, int32(15))
	v94 = v92 + int32(1)
	v95 = v94 + v79
	if base.Ui32(int32(449)) < base.Ui32(v90) {
		v78 = v94
		v79 = v95
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v98 = base.I64_extend_i32_u(v95)
	__phi105 = v20
	__phi108 = l5
	__phi109 = v7
	v105 = __phi105
	v108 = __phi108
	v109 = __phi109
	goto L20
L19:
	;
	goto L18
L20:
	;
	v119 = F_reinit_io_cache(m, v108, int32(1), int64(0), int32(0))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L3
	} else {
		goto L22
	}
L21:
	;
	v233 = v108
	goto L15
L22:
	;
	v124 = F_reinit_io_cache(m, v105, int32(2), int64(0), int32(0))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L3
	} else {
		goto L23
	}
L23:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if base.Ui32(v126) < base.Ui32(int32(22)) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v191 = int32(40)
	v197 = F_merge_buffers_2(m, l0, l1, v108, v105, l2, v180, l3+v190*v191, l3+v186*v191)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L3
	} else {
		goto L39
	}
L25:
	;
	v180 = l3
	v183 = v109
	v186 = v126
	v190 = int32(0)
	goto L24
L26:
	;
	goto L27
L27:
	;
	v137 = l3
	v138 = l3
	v141 = v109
	v143 = int32(22)
	goto L28
L28:
	;
	v150 = F_merge_buffers_2(m, l0, l1, v108, v105, l2, v138, v137, v137+int32(560))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L3
	} else {
		goto L30
	}
L29:
	;
	v180 = v164
	v183 = v162
	v186 = v169
	v190 = v168 - int32(22)
	goto L24
L30:
	;
	if v150 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v233 = v105
	goto L15
L32:
	;
	goto L33
L33:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 88, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 101556, 4)))
	if v154 != int32(1) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	F__ma_report_progress(m, v153, base.I64_extend_i32_u(v141), v98)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L3
	} else {
		goto L37
	}
L35:
	;
	v162 = v141
	goto L36
L36:
	;
	v164 = v138 + int32(40)
	v168 = v143 + int32(15)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if base.Ui32(v168) <= base.Ui32(v169) {
		v137 = v137 + int32(600)
		v138 = v164
		v141 = v162
		v143 = v168
		goto L28
	} else {
		goto L38
	}
L37:
	;
	v162 = v141 + int32(1)
	goto L36
L38:
	;
	goto L29
L39:
	;
	if v197 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v233 = v105
	goto L15
L41:
	;
	goto L42
L42:
	;
	v200 = F_my_b_flush_io_cache(m, v105, int32(1))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L3
	} else {
		goto L43
	}
L43:
	;
	if v200 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v233 = v105
	goto L15
L45:
	;
	goto L46
L46:
	;
	v202 = int32(40)
	v206 = base.I32_div_s(v180+v202-l3, v202)
	v207 = int32(1)
	v208 = v206 - v207
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v208
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 88, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 101556, 4)))
	if v212 != v207 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	F__ma_report_progress(m, v211, base.I64_extend_i32_u(v183), v98)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L3
	} else {
		goto L50
	}
L48:
	;
	v221 = v208
	v222 = v183
	goto L49
L49:
	;
	if base.Ui32(int32(30)) < base.Ui32(v221) {
		__phi105 = v108
		__phi108 = v105
		__phi109 = v222
		v105 = __phi105
		v108 = __phi108
		v109 = __phi109
		goto L20
	} else {
		goto L51
	}
L50:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v221 = v220
	v222 = v183 + int32(1)
	goto L49
L51:
	;
	goto L21
L52:
	;
	if l5 == v233 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	base.MemoryCopy(m, l5, v20, int32(160))
	goto L55
L54:
	;
	goto L55
L55:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v256 = base.B2i32(base.Ui32(int32(30)) < base.Ui32(v247))
	goto L1
}
func F_mp_rand(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	v2 = l1
	if l2 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-236)
L2:
	;
	goto L3
L3:
	;
	v9 = int32(-173)
	if l0 == int32(0) {
		v46 = v9
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return v46
L5:
	;
	if v2 <= int32(0) {
		v46 = v9
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
	if base.Ui32(v14) < base.Ui32(v2) {
		v46 = v9
		goto L4
	} else {
		goto L7
	}
L7:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v2)
	v21 = F_wc_RNG_GenerateBlock(m, l2, l0+int32(8), v2<<(uint(int32(2))%32))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v21 != 0 {
		v46 = v21
		goto L4
	} else {
		goto L10
	}
L10:
	;
	goto L11
L11:
	;
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v34 = l0 + int32(4) + v31<<(uint(int32(2))%32)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	if v35 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v46 = v39
	goto L4
L13:
	;
	return int32(0)
L14:
	;
	goto L15
L15:
	;
	v39 = F_wc_RNG_GenerateBlock(m, l2, v34, int32(4))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	if v39 == int32(0) {
		goto L11
	} else {
		goto L17
	}
L17:
	;
	goto L12
}
func F_mpvio_info(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	switch v12 - int32(1) {
	case 0, 4:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v17
	case 1:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(2)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v21
	default:
	case 3:
		v23 = int32(16)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v23
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v30 = F_getsockname(m, v25, v6+v23, v6+int32(12))
		mBase = m.M
		if v30 != 0 {
		} else {
			v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 2))))
			if v33 == int32(3) {
				v36 = int32(2)
			} else {
				v36 = int32(1)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v36
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v38
		}
	}
	m.G0 = v6 + int32(32)
	return
}
