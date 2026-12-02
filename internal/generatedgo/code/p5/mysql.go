package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_mysql_options4(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v60 int64
	_ = v60
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v94 int64
	_ = v94
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	if l1 != 0 {
		v14 = F_strlen(m, l1)
		mBase = m.M
		v15 = v14
	} else {
		v15 = v4
	}
	if l2 != 0 {
		v16 = F_strlen(m, l2)
		mBase = m.M
		v17 = v16
	} else {
		v17 = v4
	}
	if v15 == int32(0) {
		if l0 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2034)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548520, 0, 4)))
			v28 = F___stpcpy(m, l0+int32(95), v27)
			mBase = m.M
			v31 = F___stpcpy(m, l0+int32(607), v23)
			mBase = m.M
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456944, 0, 4))) = int32(2034)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548520, 0, 4)))
			v38 = F___stpcpy(m, int32(27456960), v37)
			mBase = m.M
		}
		m.G0 = v12 + int32(48)
		return
	} else {
		v40 = v12 + int32(36)
		v41 = base.I64_extend_i32_u(v15)
		if base.Ui64(v41) <= base.Ui64(int64(250)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v41)
			v69 = v12 + int32(37)
		} else {
			if base.Ui64(v41) <= base.Ui64(int64(65535)) {
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1, 2))) = uint16(v41)
				v50 = int32(252)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v50)
				v69 = v12 + int32(39)
			} else {
				if base.Ui64(v41) <= base.Ui64(int64(16777215)) {
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1, 2))) = uint16(v41)
					v57 = int32(253)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v57)
					v60 = int64(base.Ui64(v41) >> (uint(int64(16)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 3, 1))) = uint8(v60)
					v69 = v12 + int32(40)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1, 8))) = v41
					v65 = int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v65)
					v69 = v12 + int32(45)
				}
			}
		}
		v74 = v12 + int32(36)
		v75 = base.I64_extend_i32_u(v17)
		if base.Ui64(v75) <= base.Ui64(int64(250)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v75)
			v103 = v12 + int32(37)
		} else {
			if base.Ui64(v75) <= base.Ui64(int64(65535)) {
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1, 2))) = uint16(v75)
				v84 = int32(252)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v84)
				v103 = v12 + int32(39)
			} else {
				if base.Ui64(v75) <= base.Ui64(int64(16777215)) {
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1, 2))) = uint16(v75)
					v91 = int32(253)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v91)
					v94 = int64(base.Ui64(v75) >> (uint(int64(16)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 3, 1))) = uint8(v94)
					v103 = v12 + int32(40)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1, 8))) = v75
					v99 = int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v99)
					v103 = v12 + int32(45)
				}
			}
		}
		v107 = v69 + (v15 - v12 + v17) + (v103 - v12) - int32(72)
		v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
		if v108 == int32(0) {
			v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457472, 0, 4)))
			v115 = F_my_malloc(m, int32(92), int32(48))
			mBase = m.M
			v116 = m.ExcPending
			if v116 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4))) = v115
				v118 = v115
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 84, 4)))
				if base.Ui32(int32(65537)) <= base.Ui32(v119+v107) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2034)
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548520, 0, 4)))
					v131 = F___stpcpy(m, l0+int32(95), v130)
					mBase = m.M
					v134 = F___stpcpy(m, l0+int32(607), v126)
					mBase = m.M
					m.G0 = v12 + int32(48)
					return
				} else {
					v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 28, 4)))
					if v135 != 0 {
						v166 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(20))), 0, 4))) = v17 + v166
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(24))), 0, 4))) = int32(0)
						v173 = int32(16)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v173
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v15 + v166
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v173)), 0, 4))) = v12 + int32(28)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v12 + int32(36)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v12 + int32(32)
						v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457472, 0, 4)))
						v192 = F_my_multi_malloc(m, v173, v12)
						mBase = m.M
						v193 = m.ExcPending
						if v193 != 0 {
							return
						} else {
							if v192 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2008)
								v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
								v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548416, 0, 4)))
								v204 = F___stpcpy(m, l0+int32(95), v203)
								mBase = m.M
								v207 = F___stpcpy(m, l0+int32(607), v199)
								mBase = m.M
								m.G0 = v12 + int32(48)
								return
							} else {
								v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
								v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4))) = v209
								v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 4, 4))) = v15
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 12, 4))) = v17
								v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 8, 4))) = v214
								if v15 != 0 {
									base.MemoryCopy(m, v209, l1, v15)
								} else {
								}
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
								v219 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+v15)), 0, 1))) = uint8(v219)
								if v17 == v219 {
								} else {
									if v17 == int32(0) {
									} else {
										v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
										base.MemoryCopy(m, v225, l2, v17)
									}
								}
								v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
								v229 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+v17)), 0, 1))) = uint8(v229)
								v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
								v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
								v235 = F_my_hash_insert(m, v231+int32(20), v234)
								mBase = m.M
								v236 = m.ExcPending
								if v236 != 0 {
									return
								} else {
									if v235 != 0 {
										v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
										F_my_free(m, v237)
										mBase = m.M
										v239 = m.ExcPending
										if v239 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2060)
											v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
											v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548624, 0, 4)))
											v248 = F___stpcpy(m, l0+int32(95), v247)
											mBase = m.M
											v251 = F___stpcpy(m, l0+int32(607), v243)
											mBase = m.M
											m.G0 = v12 + int32(48)
											return
										}
									} else {
										v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
										v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 84, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 84, 4))) = v253 + v107
										m.G0 = v12 + int32(48)
										return
									}
								}
							}
						}
					} else {
						v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457472, 0, 4)))
						v140 = int32(0)
						v148 = F_my_hash_init2(m, v137, v118+int32(20), v140, int32(18519724), v140, v140, v140, int32(1942), int32(663), int32(1))
						mBase = m.M
						v149 = m.ExcPending
						if v149 != 0 {
							return
						} else {
							if v148 == int32(0) {
								v166 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(20))), 0, 4))) = v17 + v166
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(24))), 0, 4))) = int32(0)
								v173 = int32(16)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v173
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v15 + v166
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v173)), 0, 4))) = v12 + int32(28)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v12 + int32(36)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v12 + int32(32)
								v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457472, 0, 4)))
								v192 = F_my_multi_malloc(m, v173, v12)
								mBase = m.M
								v193 = m.ExcPending
								if v193 != 0 {
									return
								} else {
									if v192 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2008)
										v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
										v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548416, 0, 4)))
										v204 = F___stpcpy(m, l0+int32(95), v203)
										mBase = m.M
										v207 = F___stpcpy(m, l0+int32(607), v199)
										mBase = m.M
										m.G0 = v12 + int32(48)
										return
									} else {
										v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
										v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4))) = v209
										v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 4, 4))) = v15
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 12, 4))) = v17
										v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 8, 4))) = v214
										if v15 != 0 {
											base.MemoryCopy(m, v209, l1, v15)
										} else {
										}
										v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
										v219 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+v15)), 0, 1))) = uint8(v219)
										if v17 == v219 {
										} else {
											if v17 == int32(0) {
											} else {
												v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
												base.MemoryCopy(m, v225, l2, v17)
											}
										}
										v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
										v229 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+v17)), 0, 1))) = uint8(v229)
										v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
										v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
										v235 = F_my_hash_insert(m, v231+int32(20), v234)
										mBase = m.M
										v236 = m.ExcPending
										if v236 != 0 {
											return
										} else {
											if v235 != 0 {
												v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
												F_my_free(m, v237)
												mBase = m.M
												v239 = m.ExcPending
												if v239 != 0 {
													return
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2060)
													v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
													v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548624, 0, 4)))
													v248 = F___stpcpy(m, l0+int32(95), v247)
													mBase = m.M
													v251 = F___stpcpy(m, l0+int32(607), v243)
													mBase = m.M
													m.G0 = v12 + int32(48)
													return
												}
											} else {
												v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
												v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 84, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 84, 4))) = v253 + v107
												m.G0 = v12 + int32(48)
												return
											}
										}
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2008)
								v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
								v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548416, 0, 4)))
								v160 = F___stpcpy(m, l0+int32(95), v159)
								mBase = m.M
								v163 = F___stpcpy(m, l0+int32(607), v155)
								mBase = m.M
								m.G0 = v12 + int32(48)
								return
							}
						}
					}
				}
			}
		} else {
			v118 = v108
			v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 84, 4)))
			if base.Ui32(int32(65537)) <= base.Ui32(v119+v107) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2034)
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
				v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548520, 0, 4)))
				v131 = F___stpcpy(m, l0+int32(95), v130)
				mBase = m.M
				v134 = F___stpcpy(m, l0+int32(607), v126)
				mBase = m.M
				m.G0 = v12 + int32(48)
				return
			} else {
				v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 28, 4)))
				if v135 != 0 {
					v166 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(20))), 0, 4))) = v17 + v166
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(24))), 0, 4))) = int32(0)
					v173 = int32(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v173
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v15 + v166
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v173)), 0, 4))) = v12 + int32(28)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v12 + int32(36)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v12 + int32(32)
					v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457472, 0, 4)))
					v192 = F_my_multi_malloc(m, v173, v12)
					mBase = m.M
					v193 = m.ExcPending
					if v193 != 0 {
						return
					} else {
						if v192 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2008)
							v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
							v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548416, 0, 4)))
							v204 = F___stpcpy(m, l0+int32(95), v203)
							mBase = m.M
							v207 = F___stpcpy(m, l0+int32(607), v199)
							mBase = m.M
							m.G0 = v12 + int32(48)
							return
						} else {
							v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
							v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4))) = v209
							v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 4, 4))) = v15
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 12, 4))) = v17
							v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 8, 4))) = v214
							if v15 != 0 {
								base.MemoryCopy(m, v209, l1, v15)
							} else {
							}
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
							v219 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+v15)), 0, 1))) = uint8(v219)
							if v17 == v219 {
							} else {
								if v17 == int32(0) {
								} else {
									v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
									base.MemoryCopy(m, v225, l2, v17)
								}
							}
							v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
							v229 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+v17)), 0, 1))) = uint8(v229)
							v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
							v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
							v235 = F_my_hash_insert(m, v231+int32(20), v234)
							mBase = m.M
							v236 = m.ExcPending
							if v236 != 0 {
								return
							} else {
								if v235 != 0 {
									v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
									F_my_free(m, v237)
									mBase = m.M
									v239 = m.ExcPending
									if v239 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2060)
										v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
										v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548624, 0, 4)))
										v248 = F___stpcpy(m, l0+int32(95), v247)
										mBase = m.M
										v251 = F___stpcpy(m, l0+int32(607), v243)
										mBase = m.M
										m.G0 = v12 + int32(48)
										return
									}
								} else {
									v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
									v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 84, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 84, 4))) = v253 + v107
									m.G0 = v12 + int32(48)
									return
								}
							}
						}
					}
				} else {
					v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457472, 0, 4)))
					v140 = int32(0)
					v148 = F_my_hash_init2(m, v137, v118+int32(20), v140, int32(18519724), v140, v140, v140, int32(1942), int32(663), int32(1))
					mBase = m.M
					v149 = m.ExcPending
					if v149 != 0 {
						return
					} else {
						if v148 == int32(0) {
							v166 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(20))), 0, 4))) = v17 + v166
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(24))), 0, 4))) = int32(0)
							v173 = int32(16)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v173
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v15 + v166
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v173)), 0, 4))) = v12 + int32(28)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v12 + int32(36)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v12 + int32(32)
							v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457472, 0, 4)))
							v192 = F_my_multi_malloc(m, v173, v12)
							mBase = m.M
							v193 = m.ExcPending
							if v193 != 0 {
								return
							} else {
								if v192 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2008)
									v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
									v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548416, 0, 4)))
									v204 = F___stpcpy(m, l0+int32(95), v203)
									mBase = m.M
									v207 = F___stpcpy(m, l0+int32(607), v199)
									mBase = m.M
									m.G0 = v12 + int32(48)
									return
								} else {
									v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
									v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4))) = v209
									v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 4, 4))) = v15
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 12, 4))) = v17
									v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 8, 4))) = v214
									if v15 != 0 {
										base.MemoryCopy(m, v209, l1, v15)
									} else {
									}
									v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
									v219 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+v15)), 0, 1))) = uint8(v219)
									if v17 == v219 {
									} else {
										if v17 == int32(0) {
										} else {
											v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
											base.MemoryCopy(m, v225, l2, v17)
										}
									}
									v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
									v229 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+v17)), 0, 1))) = uint8(v229)
									v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
									v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
									v235 = F_my_hash_insert(m, v231+int32(20), v234)
									mBase = m.M
									v236 = m.ExcPending
									if v236 != 0 {
										return
									} else {
										if v235 != 0 {
											v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
											F_my_free(m, v237)
											mBase = m.M
											v239 = m.ExcPending
											if v239 != 0 {
												return
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2060)
												v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
												v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548624, 0, 4)))
												v248 = F___stpcpy(m, l0+int32(95), v247)
												mBase = m.M
												v251 = F___stpcpy(m, l0+int32(607), v243)
												mBase = m.M
												m.G0 = v12 + int32(48)
												return
											}
										} else {
											v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
											v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 84, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 84, 4))) = v253 + v107
											m.G0 = v12 + int32(48)
											return
										}
									}
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2008)
							v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
							v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548416, 0, 4)))
							v160 = F___stpcpy(m, l0+int32(95), v159)
							mBase = m.M
							v163 = F___stpcpy(m, l0+int32(607), v155)
							mBase = m.M
							m.G0 = v12 + int32(48)
							return
						}
					}
				}
			}
		}
	}
}
func F_mysql_real_connect(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v339 int32
	_ = v339
	var v346 int32
	_ = v346
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397, v397__h uint64
	_, _ = v397, v397__h
	var v404 int32
	_ = v404
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v453 int32
	_ = v453
	var v461 int32
	_ = v461
	var v469 int32
	_ = v469
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v645 int32
	_ = v645
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v689 int32
	_ = v689
	var v694 int32
	_ = v694
	var v701 int32
	_ = v701
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v735 int32
	_ = v735
	var v741 int32
	_ = v741
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v776 int32
	_ = v776
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v824 int32
	_ = v824
	var v826 int32
	_ = v826
	var v830 int32
	_ = v830
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v840 int32
	_ = v840
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v850 int32
	_ = v850
	var v852 int32
	_ = v852
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v873 int32
	_ = v873
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v884 int32
	_ = v884
	var v889 int32
	_ = v889
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v922 int32
	_ = v922
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v942 int32
	_ = v942
	var v945 int32
	_ = v945
	var v948 int32
	_ = v948
	var v950 int32
	_ = v950
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v968 int32
	_ = v968
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v987 int32
	_ = v987
	var v989 int32
	_ = v989
	var v991 int32
	_ = v991
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v997 int32
	_ = v997
	var v1001 int32
	_ = v1001
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1008 int32
	_ = v1008
	var v1013 int32
	_ = v1013
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1039 int32
	_ = v1039
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1047 int32
	_ = v1047
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1053 int32
	_ = v1053
	var v1055 int32
	_ = v1055
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1073 int32
	_ = v1073
	var v1087 int32
	_ = v1087
	var v1088 int32
	_ = v1088
	var v1089 int32
	_ = v1089
	var v1090 int32
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1093 int32
	_ = v1093
	var v1094 int32
	_ = v1094
	var v1097 int32
	_ = v1097
	var v1098 int32
	_ = v1098
	var v1101 int32
	_ = v1101
	var v1103 int32
	_ = v1103
	var v1108 int32
	_ = v1108
	var v1109 int32
	_ = v1109
	var v1116 int32
	_ = v1116
	var v1124 int32
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1135 int32
	_ = v1135
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1148 int32
	_ = v1148
	var v1150 int32
	_ = v1150
	var v1152 int32
	_ = v1152
	var v1167 int64
	_ = v1167
	var v1170 int32
	_ = v1170
	var v1171 int32
	_ = v1171
	var v1174 int32
	_ = v1174
	var v1176 int32
	_ = v1176
	var v1178 int32
	_ = v1178
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1196 int32
	_ = v1196
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1226 int32
	_ = v1226
	var v1227 int32
	_ = v1227
	var v1229 int32
	_ = v1229
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1237 int32
	_ = v1237
	var v1238 int32
	_ = v1238
	var v1241 int32
	_ = v1241
	var v1242 int32
	_ = v1242
	var v1245 int32
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1249 int32
	_ = v1249
	var v1250 int32
	_ = v1250
	var v1253 int32
	_ = v1253
	var v1254 int32
	_ = v1254
	var v1257 int32
	_ = v1257
	var v1258 int32
	_ = v1258
	var v1262 int32
	_ = v1262
	var v1266 int32
	_ = v1266
	var v1270 int32
	_ = v1270
	var v1274 int32
	_ = v1274
	var v1276 int32
	_ = v1276
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1283 int32
	_ = v1283
	var v1284 int32
	_ = v1284
	var v1287 int32
	_ = v1287
	var v1291 int32
	_ = v1291
	var v1293 int32
	_ = v1293
	var v1295 int32
	_ = v1295
	var v1298 int32
	_ = v1298
	var v1301 int32
	_ = v1301
	var v1306 int32
	_ = v1306
	var v1307 int32
	_ = v1307
	var v1311 int32
	_ = v1311
	var v1313 int32
	_ = v1313
	var v1314 int32
	_ = v1314
	var v1317 int32
	_ = v1317
	var v1318 int32
	_ = v1318
	var v1319 int32
	_ = v1319
	var v1320 int32
	_ = v1320
	var v1323 int32
	_ = v1323
	var v1326 int32
	_ = v1326
	var v1327 int32
	_ = v1327
	var v1331 int32
	_ = v1331
	var v1335 int32
	_ = v1335
	var v1336 int32
	_ = v1336
	var v1339 int32
	_ = v1339
	var v1340 int32
	_ = v1340
	var v1343 int32
	_ = v1343
	var v1350 int32
	_ = v1350
	var v1351 int32
	_ = v1351
	var v1352 int32
	_ = v1352
	var v1353 int32
	_ = v1353
	var v1355 int32
	_ = v1355
	var v1356 int32
	_ = v1356
	var v1358 int32
	_ = v1358
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1379 int32
	_ = v1379
	var v1382 int32
	_ = v1382
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1392 int32
	_ = v1392
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1400 int32
	_ = v1400
	var v1405 int32
	_ = v1405
	var v1417 int32
	_ = v1417
	var v1418 int32
	_ = v1418
	var v1419 int32
	_ = v1419
	var v1422 int32
	_ = v1422
	var v1425 int32
	_ = v1425
	var v1426 int32
	_ = v1426
	var v1427 int32
	_ = v1427
	var v1428 int32
	_ = v1428
	var v1429 int32
	_ = v1429
	var v1430 int32
	_ = v1430
	var v1433 int32
	_ = v1433
	var v1434 int32
	_ = v1434
	var v1439 int32
	_ = v1439
	var v1440 int32
	_ = v1440
	var v1444 int32
	_ = v1444
	var v1446 int32
	_ = v1446
	var v1448 int32
	_ = v1448
	var v1449 int32
	_ = v1449
	var v1450 int32
	_ = v1450
	var v1460 int32
	_ = v1460
	var v1461 int32
	_ = v1461
	var v1463 int32
	_ = v1463
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1471 int32
	_ = v1471
	var v1474 int32
	_ = v1474
	var v1475 int32
	_ = v1475
	var v1476 int32
	_ = v1476
	var v1479 int32
	_ = v1479
	var v1482 int32
	_ = v1482
	var v1486 int32
	_ = v1486
	var v1488 int32
	_ = v1488
	var v1492 int32
	_ = v1492
	var v1496 int32
	_ = v1496
	var v1497 int32
	_ = v1497
	var v1498 int32
	_ = v1498
	var v1503 int32
	_ = v1503
	var v1515 int32
	_ = v1515
	var v1516 int32
	_ = v1516
	var v1517 int32
	_ = v1517
	var v1520 int32
	_ = v1520
	var v1521 int32
	_ = v1521
	var v1522 int32
	_ = v1522
	var v1524 int32
	_ = v1524
	var v1538 int32
	_ = v1538
	var v1539 int32
	_ = v1539
	var v1542 int32
	_ = v1542
	var v1556 int32
	_ = v1556
	var v1557 int32
	_ = v1557
	var v1564 int32
	_ = v1564
	var v1565 int32
	_ = v1565
	var v1568 int32
	_ = v1568
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1578 int32
	_ = v1578
	var v1580 int32
	_ = v1580
	var v1584 int32
	_ = v1584
	var v1587 int32
	_ = v1587
	var v1588 int32
	_ = v1588
	var v1589 int32
	_ = v1589
	var v1590 int32
	_ = v1590
	var v1591 int32
	_ = v1591
	var v1599 int32
	_ = v1599
	var v1602 int32
	_ = v1602
	var v1603 int32
	_ = v1603
	var v1609 int64
	_ = v1609
	var v1619 int64
	_ = v1619
	var v1623 int64
	_ = v1623
	var v1626 int64
	_ = v1626
	var v1633 int64
	_ = v1633
	var v1634 int64
	_ = v1634
	var v1637 int32
	_ = v1637
	var v1640 int32
	_ = v1640
	var v1641 int32
	_ = v1641
	var v1647 int64
	_ = v1647
	var v1657 int64
	_ = v1657
	var v1661 int64
	_ = v1661
	var v1664 int64
	_ = v1664
	var v1671 int64
	_ = v1671
	var v1672 int64
	_ = v1672
	var v1674 int64
	_ = v1674
	var v1679 int32
	_ = v1679
	var v1680 int32
	_ = v1680
	var v1685 int32
	_ = v1685
	var v1689 int32
	_ = v1689
	var v1694 int32
	_ = v1694
	var v1701 int32
	_ = v1701
	var v1703 int32
	_ = v1703
	var v1704 int32
	_ = v1704
	var v1708 int32
	_ = v1708
	var v1711 int32
	_ = v1711
	var v1712 int32
	_ = v1712
	var v1718 int32
	_ = v1718
	var v1728 int32
	_ = v1728
	var v1732 int32
	_ = v1732
	var v1735 int32
	_ = v1735
	var v1742 int32
	_ = v1742
	var v1743 int32
	_ = v1743
	var v1746 int32
	_ = v1746
	var v1748 int32
	_ = v1748
	var v1751 int32
	_ = v1751
	var v1758 int32
	_ = v1758
	var v1759 int32
	_ = v1759
	var v1760 int32
	_ = v1760
	var v1761 int32
	_ = v1761
	var v1763 int32
	_ = v1763
	var v1765 int32
	_ = v1765
	var v1767 int32
	_ = v1767
	var v1771 int32
	_ = v1771
	var v1773 int32
	_ = v1773
	var v1779 int32
	_ = v1779
	var v1782 int32
	_ = v1782
	var v1783 int32
	_ = v1783
	var v1784 int32
	_ = v1784
	var v1794 int32
	_ = v1794
	var v1797 int32
	_ = v1797
	var v1798 int32
	_ = v1798
	var v1799 int32
	_ = v1799
	var v1812 int32
	_ = v1812
	var v1817 int32
	_ = v1817
	var v1818 int32
	_ = v1818
	var v1819 int32
	_ = v1819
	var v1820 int32
	_ = v1820
	var v1829 int32
	_ = v1829
	var v1839 int32
	_ = v1839
	var v1850 int32
	_ = v1850
	var v1852 int32
	_ = v1852
	var v1857 int32
	_ = v1857
	var v1858 int32
	_ = v1858
	var v1862 int32
	_ = v1862
	var v1864 int32
	_ = v1864
	var v1866 int32
	_ = v1866
	var v1872 int32
	_ = v1872
	var v1873 int32
	_ = v1873
	var v1874 int32
	_ = v1874
	var v1878 int32
	_ = v1878
	var v1885 int32
	_ = v1885
	var v1922 int32
	_ = v1922
	var v1925 int32
	_ = v1925
	var v1926 int32
	_ = v1926
	var v1927 int32
	_ = v1927
	var v1929 int32
	_ = v1929
	var v1931 int32
	_ = v1931
	var v1933 int32
	_ = v1933
	var v1934 int32
	_ = v1934
	var v1936 int32
	_ = v1936
	var v1938 int32
	_ = v1938
	var v1940 int32
	_ = v1940
	var v1943 int32
	_ = v1943
	var v1944 int32
	_ = v1944
	var v1947 int32
	_ = v1947
	var v1951 int32
	_ = v1951
	var v1956 int32
	_ = v1956
	var v1959 int32
	_ = v1959
	var v1961 int32
	_ = v1961
	var v1967 int32
	_ = v1967
	var v1975 int32
	_ = v1975
	var v1976 int32
	_ = v1976
	var v1984 int32
	_ = v1984
	var v1985 int32
	_ = v1985
	var v1988 int32
	_ = v1988
	var v1989 int32
	_ = v1989
	var v1992 int32
	_ = v1992
	var v1999 int32
	_ = v1999
	var v2000 int32
	_ = v2000
	var v2005 int32
	_ = v2005
	var v2009 int32
	_ = v2009
	var v2011 int32
	_ = v2011
	var v2015 int32
	_ = v2015
	var v2024 int32
	_ = v2024
	var v2032 int32
	_ = v2032
	var v2035 int32
	_ = v2035
	var v2039 int32
	_ = v2039
	var v2040 int32
	_ = v2040
	var v2041 int32
	_ = v2041
	var v2044 int32
	_ = v2044
	var v2049 int32
	_ = v2049
	var v2050 int32
	_ = v2050
	var v2054 int32
	_ = v2054
	var v2056 int32
	_ = v2056
	var v2060 int32
	_ = v2060
	var v2061 int32
	_ = v2061
	var v2064 int32
	_ = v2064
	var v2065 int32
	_ = v2065
	var v2066 int32
	_ = v2066
	var v2067 int32
	_ = v2067
	var v2074 int32
	_ = v2074
	var v2095 int32
	_ = v2095
	var v2096 int32
	_ = v2096
	var v2097 int32
	_ = v2097
	var v2098 int32
	_ = v2098
	var v2122 int32
	_ = v2122
	var v2123 int32
	_ = v2123
	var v2124 int32
	_ = v2124
	var v2128 int32
	_ = v2128
	var v2130 int32
	_ = v2130
	var v2131 int32
	_ = v2131
	var v2133 int32
	_ = v2133
	var v2147 int32
	_ = v2147
	var v2148 int32
	_ = v2148
	var v2151 int32
	_ = v2151
	var v2165 int32
	_ = v2165
	var v2166 int32
	_ = v2166
	var v2168 int32
	_ = v2168
	var v2175 int32
	_ = v2175
	var v2176 int32
	_ = v2176
	var v2179 int32
	_ = v2179
	var v2182 int32
	_ = v2182
	var v2183 int32
	_ = v2183
	var v2184 int32
	_ = v2184
	var v2185 int32
	_ = v2185
	var v2187 int32
	_ = v2187
	var v2188 int32
	_ = v2188
	var v2194 int32
	_ = v2194
	var v2244 int32
	_ = v2244
	var v2245 int32
	_ = v2245
	var v2247 int32
	_ = v2247
	var v2248 int32
	_ = v2248
	var v2250 int32
	_ = v2250
	var v2251 int32
	_ = v2251
	var v2253 int32
	_ = v2253
	var v2254 int32
	_ = v2254
	var v2256 int32
	_ = v2256
	var v2257 int32
	_ = v2257
	var v2260 int32
	_ = v2260
	var v2264 int32
	_ = v2264
	var v2266 int32
	_ = v2266
	var v2275 int32
	_ = v2275
	var v2300 int32
	_ = v2300
	var v2328 int32
	_ = v2328
	var v2329 int32
	_ = v2329
	var v2335 int32
	_ = v2335
	var v2339 int32
	_ = v2339
	var v2340 int32
	_ = v2340
	var v2342 int32
	_ = v2342
	var v2343 int32
	_ = v2343
	var v2345 int32
	_ = v2345
	var v2348 int32
	_ = v2348
	var v2352 int32
	_ = v2352
	var v2353 int32
	_ = v2353
	var v2354 int32
	_ = v2354
	var v2355 int32
	_ = v2355
	var v2356 int32
	_ = v2356
	var v2357 int32
	_ = v2357
	var v2359 int32
	_ = v2359
	var v2362 int32
	_ = v2362
	var v2364 int32
	_ = v2364
	var v2365 int32
	_ = v2365
	var v2366 int32
	_ = v2366
	var v2368 int32
	_ = v2368
	var v2370 int32
	_ = v2370
	var v2371 int32
	_ = v2371
	var v2373 int32
	_ = v2373
	var v2376 int32
	_ = v2376
	var v2377 int32
	_ = v2377
	var v2384 int32
	_ = v2384
	var v2385 int32
	_ = v2385
	var v2387 int32
	_ = v2387
	var v2388 int32
	_ = v2388
	var v2390 int32
	_ = v2390
	var v2395 int32
	_ = v2395
	var v2402 int32
	_ = v2402
	var v2403 int32
	_ = v2403
	var v2404 int32
	_ = v2404
	var v2406 int32
	_ = v2406
	var v2408 int32
	_ = v2408
	var v2411 int32
	_ = v2411
	var v2412 int32
	_ = v2412
	var v2413 int32
	_ = v2413
	var v2416 int32
	_ = v2416
	var v2417 int32
	_ = v2417
	var v2418 int32
	_ = v2418
	var v2419 int32
	_ = v2419
	var v2420 int32
	_ = v2420
	var v2421 int32
	_ = v2421
	var v2422 int32
	_ = v2422
	var v2423 int32
	_ = v2423
	var v2424 int32
	_ = v2424
	var v2427 int32
	_ = v2427
	var v2429 int32
	_ = v2429
	var v2431 int32
	_ = v2431
	var v2432 int32
	_ = v2432
	var v2433 int32
	_ = v2433
	var v2434 int32
	_ = v2434
	var v2437 int32
	_ = v2437
	var v2438 int32
	_ = v2438
	var v2441 int32
	_ = v2441
	var v2443 int32
	_ = v2443
	var v2446 int32
	_ = v2446
	var v2447 int32
	_ = v2447
	var v2450 int32
	_ = v2450
	var v2452 int32
	_ = v2452
	var v2457 int32
	_ = v2457
	var v2459 int32
	_ = v2459
	var v2466 int32
	_ = v2466
	var v2467 int32
	_ = v2467
	var v2468 int32
	_ = v2468
	var v2470 int32
	_ = v2470
	var v2474 int32
	_ = v2474
	var v2475 int32
	_ = v2475
	var v2479 int32
	_ = v2479
	var v2484 int32
	_ = v2484
	var v2492 int32
	_ = v2492
	var v2495 int32
	_ = v2495
	var v2496 int32
	_ = v2496
	var v2497 int32
	_ = v2497
	var v2499 int32
	_ = v2499
	var v2503 int32
	_ = v2503
	var v2504 int32
	_ = v2504
	var v2508 int32
	_ = v2508
	var v2513 int32
	_ = v2513
	var v2519 int32
	_ = v2519
	var v2521 int32
	_ = v2521
	var v2522 int32
	_ = v2522
	var v2525 int32
	_ = v2525
	var v2530 int32
	_ = v2530
	var v2536 int32
	_ = v2536
	var v2537 int32
	_ = v2537
	var v2538 int32
	_ = v2538
	var v2540 int32
	_ = v2540
	var v2542 int32
	_ = v2542
	var v2543 int32
	_ = v2543
	var v2548 int32
	_ = v2548
	var v2549 int32
	_ = v2549
	var v2551 int32
	_ = v2551
	var v2554 int64
	_ = v2554
	var v2558 int32
	_ = v2558
	var v2561 int32
	_ = v2561
	var v2562 int32
	_ = v2562
	var v2563 int64
	_ = v2563
	var v2566 int32
	_ = v2566
	var v2569 int32
	_ = v2569
	var v2570 int32
	_ = v2570
	var v2575 int32
	_ = v2575
	var v2576 int32
	_ = v2576
	var v2588 int32
	_ = v2588
	var v2594 int32
	_ = v2594
	var v2596 int32
	_ = v2596
	var v2598 int32
	_ = v2598
	var v2599 int32
	_ = v2599
	var v2600 int32
	_ = v2600
	var v2606 int32
	_ = v2606
	var v2609 int32
	_ = v2609
	var v2612 int32
	_ = v2612
	var v2617 int32
	_ = v2617
	var v2639 int32
	_ = v2639
	var v2640 int32
	_ = v2640
	var v2641 int32
	_ = v2641
	var v2642 int32
	_ = v2642
	var v2643 int32
	_ = v2643
	var v2644 int32
	_ = v2644
	var v2645 int32
	_ = v2645
	var v2646 int32
	_ = v2646
	var v2650 int32
	_ = v2650
	var v2653 int32
	_ = v2653
	var v2678 int32
	_ = v2678
	var v2705 int32
	_ = v2705
	var v2707 int32
	_ = v2707
	var v2708 int32
	_ = v2708
	var v2712 int32
	_ = v2712
	var v2714 int32
	_ = v2714
	var v2719 int32
	_ = v2719
	v24 = m.G0
	v26 = v24 - int32(384)
	m.G0 = v26
	v28 = m.G1
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(372))), 0, 4)))
	goto L1
L1:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4)))
	if v32 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	m.G0 = v26 + int32(384)
	return v2719
L3:
	;
	v34 = int32(2058)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	if l0 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	goto L5
L5:
	;
	if l1 != 0 {
		goto L17
	} else {
		goto L18
	}
L6:
	;
	v2719 = int32(0)
	goto L2
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v34
	goto L11
L8:
	;
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456944, 0, 4))) = v34
	goto L14
L11:
	;
	goto L12
L12:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548616, 0, 4)))
	v51 = F_strcpy(m, l0+int32(95), v50)
	mBase = m.M
	v54 = F_strcpy(m, l0+int32(607), v36)
	mBase = m.M
	goto L6
L14:
	;
	goto L15
L15:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548616, 0, 4)))
	v69 = F_strcpy(m, int32(27456960), v68)
	mBase = m.M
	goto L6
L16:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 860, 4)))
	if v73 != int32(14) {
		goto L22
	} else {
		goto L23
	}
L17:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v70 != 0 {
		v72 = l1
		goto L16
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4)))
	v72 = v71
	goto L16
L20:
	;
	goto L19
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4))) = int32(18548096)
	v2328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 4)))
	v2329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	if v2329 == int32(0) {
		goto L623
	} else {
		goto L624
	}
L22:
	;
	if v73 != int32(16) {
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v115 = m.G0
	v117 = v115 - int32(1072)
	m.G0 = v117
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v119 != 0 {
		goto L39
	} else {
		goto L40
	}
L25:
	;
	if v72 == int32(0) {
		goto L21
	} else {
		goto L26
	}
L26:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	if v80 == int32(0) {
		goto L21
	} else {
		goto L27
	}
L27:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8435109, 0, 1))))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	if v87 == int32(0) {
		v110 = v86
		v111 = v87
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v111-v110 == int32(0) {
		goto L21
	} else {
		goto L36
	}
L29:
	;
	goto L28
L30:
	;
	if v86 != v87 {
		v110 = v86
		v111 = v87
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v95 = v72 + int32(1)
	v96 = int32(8435110)
	goto L32
L32:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
	if v100 == int32(0) {
		v110 = v99
		v111 = v100
		goto L29
	} else {
		goto L34
	}
L33:
	;
	v110 = v99
	v111 = v100
	goto L29
L34:
	;
	v103 = int32(1)
	if v99 == v100 {
		v95 = v95 + v103
		v96 = v96 + v103
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	goto L24
L37:
	;
	m.G0 = v117 + int32(1072)
	v2719 = v2300
	goto L2
L38:
	;
	v2300 = int32(0)
	goto L37
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2058)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548616, 0, 4)))
	v128 = F___stpcpy(m, l0+int32(95), v127)
	mBase = m.M
	goto L42
L40:
	;
	goto L41
L41:
	;
	v132 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 936, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4))) = int32(18548812)
	v139 = l0 + int32(760)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	if v141 == v132 {
		goto L46
	} else {
		goto L47
	}
L42:
	;
	v131 = F___stpcpy(m, l0+int32(607), v123)
	mBase = m.M
	goto L43
L43:
	;
	goto L38
L44:
	;
	F_end_server(m, l0)
	mBase = m.M
	v2244 = m.ExcPending
	if v2244 != 0 {
		goto L50
	} else {
		goto L610
	}
L45:
	;
	if v72 != 0 {
		goto L56
	} else {
		goto L57
	}
L46:
	;
	if v140 == int32(0) {
		goto L45
	} else {
		goto L49
	}
L47:
	;
	v147 = v141
	goto L48
L48:
	;
	F_mysql_read_default_options(m, v139, v147, v140)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v147 = int32(8413246)
	goto L48
L50:
	;
	return int32(0)
L51:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	F_my_free(m, v152)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 4)))
	F_my_free(m, v155)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L50
	} else {
		goto L53
	}
L53:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 8))) = int64(0)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	if v160 == int32(-1) {
		goto L44
	} else {
		goto L54
	}
L54:
	;
	goto L45
L55:
	;
	if l2 != 0 {
		goto L61
	} else {
		goto L62
	}
L56:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	if v164 != 0 {
		v166 = v72
		goto L55
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4)))
	v166 = v165
	goto L55
L59:
	;
	goto L58
L60:
	;
	if l3 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L61:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v167 != 0 {
		v171 = l2
		goto L60
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 788, 4)))
	if v168 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L63
L65:
	;
	v170 = v168
	goto L67
L66:
	;
	v170 = int32(8951523)
	goto L67
L67:
	;
	v171 = v170
	goto L60
L68:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
	if v174 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	v183 = l3
	goto L70
L70:
	;
	if l4 != 0 {
		goto L79
	} else {
		goto L80
	}
L71:
	;
	v178 = F_getenv(m, int32(8784958))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L50
	} else {
		goto L74
	}
L72:
	;
	v180 = v174
	goto L73
L73:
	;
	if v180 != 0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v180 = v178
	goto L73
L75:
	;
	v182 = v180
	goto L77
L76:
	;
	v182 = int32(8951523)
	goto L77
L77:
	;
	v183 = v182
	goto L70
L78:
	;
	if l5 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L79:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	if v184 != 0 {
		v186 = l4
		goto L78
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
	v186 = v185
	goto L78
L82:
	;
	goto L81
L83:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4)))
	v190 = v189
	goto L85
L84:
	;
	v190 = l5
	goto L85
L85:
	;
	if l6 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 4)))
	v194 = v193
	goto L88
L87:
	;
	v194 = l6
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = int32(2)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v197 != 0 {
		goto L92
	} else {
		goto L93
	}
L89:
	;
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 188, 4)))
	v787 = m.T0[v786].(func(*base.Module, int32, int32) int32)(m, v730, int32(1))
	mBase = m.M
	v788 = m.ExcPending
	if v788 != 0 {
		goto L50
	} else {
		goto L240
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2047)
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548572, 0, 4)))
	v781 = F___stpcpy(m, l0+int32(95), v780)
	mBase = m.M
	goto L238
L91:
	;
	v723 = m.G1
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723+int32(372))), 0, 4)))
	goto L232
L92:
	;
	v701 = v166
	v705 = v190
	v706 = v194
	v709 = v197
	v712 = int32(0)
	goto L91
L93:
	;
	goto L94
L94:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	switch v199 {
	case 0, 2:
		goto L96
	default:
		goto L95
	}
L95:
	;
	if base.Ui32(int32(1)) < base.Ui32(v199) {
		goto L90
	} else {
		goto L150
	}
L96:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456940, 0, 4)))
	if v194|v201 == int32(0) {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	if v166 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8435109, 0, 1))))
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
	if v209 == int32(0) {
		v232 = v208
		v233 = v209
		goto L102
	} else {
		goto L103
	}
L99:
	;
	goto L100
L100:
	;
	v238 = F_socket(m, int32(3), int32(1), int32(0))
	mBase = m.M
	if v238 == int32(-1) {
		goto L110
	} else {
		goto L111
	}
L101:
	;
	if v233-v232 != 0 {
		goto L95
	} else {
		goto L109
	}
L102:
	;
	goto L101
L103:
	;
	if v208 != v209 {
		v232 = v208
		v233 = v209
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v217 = v166 + int32(1)
	v218 = int32(8435110)
	goto L105
L105:
	;
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 1))))
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))))
	if v222 == int32(0) {
		v232 = v221
		v233 = v222
		goto L102
	} else {
		goto L107
	}
L106:
	;
	v232 = v221
	v233 = v222
	goto L102
L107:
	;
	v225 = int32(1)
	if v221 == v222 {
		v217 = v217 + v225
		v218 = v218 + v225
		goto L105
	} else {
		goto L108
	}
L108:
	;
	goto L106
L109:
	;
	goto L100
L110:
	;
	v241 = m.G1
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 192, 4))) = v242
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548388, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2001), v246, v248, v117+int32(192))
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L50
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v255 = F_vio_new(m, v238, int32(2), int32(3))
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L50
	} else {
		goto L114
	}
L113:
	;
	goto L44
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v255
	if v255 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v260 = int32(2047)
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	if l0 != 0 {
		goto L119
	} else {
		goto L120
	}
L116:
	;
	goto L117
L117:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548424, 0, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456940, 0, 4)))
	v302 = v117 + int32(272)
	base.MemoryFill(m, v302, int32(0), int32(112))
	v306 = int32(3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 272, 2))) = uint16(v306)
	if v194 != 0 {
		goto L128
	} else {
		goto L129
	}
L118:
	;
	v296 = F___wrap_close(m, v238)
	mBase = m.M
	goto L44
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v260
	goto L123
L120:
	;
	goto L121
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456944, 0, 4))) = v260
	goto L126
L123:
	;
	goto L124
L124:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548572, 0, 4)))
	v277 = F_strcpy(m, l0+int32(95), v276)
	mBase = m.M
	v280 = F_strcpy(m, l0+int32(607), v262)
	mBase = m.M
	goto L118
L126:
	;
	goto L127
L127:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548572, 0, 4)))
	v295 = F_strcpy(m, int32(27456960), v294)
	mBase = m.M
	goto L118
L128:
	;
	v312 = v194
	goto L130
L129:
	;
	v312 = v300
	goto L130
L130:
	;
	goto L133
L131:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(760))), 0, 4)))
	if base.Ui32(v346-int32(2147484)) < base.Ui32(int32(-2147483)) {
		goto L140
	} else {
		goto L141
	}
L132:
	;
	goto L131
L133:
	;
	v315 = v302 | int32(2)
	v316 = v312
	v317 = int32(107)
	goto L136
L135:
	;
	v333 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 1))) = uint8(v333)
	goto L132
L136:
	;
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 1))) = uint8(v319)
	if v319 == int32(0) {
		goto L132
	} else {
		goto L138
	}
L137:
	;
	goto L135
L138:
	;
	v323 = int32(1)
	v324 = v315 + v323
	v328 = v317 - v323
	if v328 != 0 {
		v315 = v324
		v316 = v316 + v323
		v317 = v328
		goto L136
	} else {
		goto L139
	}
L139:
	;
	goto L137
L140:
	;
	v353 = int32(-1)
	goto L142
L141:
	;
	v353 = v346 * int32(1000)
	goto L142
L142:
	;
	v354 = F_vio_socket_connect(m, v339, v117+int32(272), int32(112), v353)
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L50
	} else {
		goto L143
	}
L143:
	;
	if v354 != 0 {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 208, 4))) = v312
	v357 = m.G1
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 212, 4))) = v358
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548392, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2002), v362, v364, v117+int32(208))
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L50
	} else {
		goto L147
	}
L145:
	;
	goto L146
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = int32(2)
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v377 == int32(0) {
		goto L90
	} else {
		goto L149
	}
L147:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 160, 4)))
	m.T0[v370].(func(*base.Module, int32))(m, v369)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L50
	} else {
		goto L148
	}
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	goto L44
L149:
	;
	v701 = int32(8435109)
	v705 = v190
	v706 = v312
	v709 = v377
	v712 = v298
	goto L91
L150:
	;
	if v166 != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v384 = v166
	goto L153
L152:
	;
	v384 = int32(8435109)
	goto L153
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 176, 4))) = v384
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456936, 0, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548428, 0, 4)))
	v395 = F_my_snprintf(m, v117+int32(384), int32(675), v392, v117+int32(176))
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L50
	} else {
		goto L154
	}
L154:
	;
	v397, v397__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v117, int32(288), v397, v397__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 272, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 280, 8))) = int64(25769803777)
	if v190 != 0 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v404 = v190
	goto L157
L156:
	;
	v404 = v387
	goto L157
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 160, 4))) = v404
	v412 = F_my_snprintf(m, v117+int32(224), int32(32), int32(8697972), v117+int32(160))
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L50
	} else {
		goto L158
	}
L158:
	;
	v420 = F_getaddrinfo(m, v384, v117+int32(224), v117+int32(272), v117+int32(268))
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L50
	} else {
		goto L160
	}
L159:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v694 == int32(0) {
		goto L90
	} else {
		goto L231
	}
L160:
	;
	if v420 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 268, 4)))
	if v424 == int32(0) {
		goto L166
	} else {
		goto L167
	}
L162:
	;
	goto L163
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 144, 4))) = v384
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 148, 4))) = v420
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548404, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2005), v683, v685, v117+int32(144))
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L50
	} else {
		goto L230
	}
L164:
	;
	if v605 == int32(0) {
		goto L159
	} else {
		goto L228
	}
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v645
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548400, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2004), v661, v663, v117)
	mBase = m.M
	v665 = m.ExcPending
	if v665 != 0 {
		goto L50
	} else {
		goto L227
	}
L166:
	;
	v427 = int32(0)
	v431 = v427
	v432 = v427
	goto L170
L167:
	;
	goto L168
L168:
	;
	v453 = m.G1
	v461 = v424
	v469 = int32(-1)
	goto L176
L169:
	;
	v645 = int32(0)
	goto L165
L170:
	;
	v436 = v432 + int32(1)
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 28, 4)))
	if v437 != 0 {
		v431 = v437
		v432 = v436
		goto L170
	} else {
		goto L172
	}
L171:
	;
	v438 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 68, 2))))
	v441 = v431 + v438*int32(-80)
	v443 = v441 - int32(-64)
	F___lock(m, v443)
	mBase = m.M
	v445 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 70, 2))))
	v446 = v445 - v436
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 70, 2))) = uint16(v446)
	if v436&int32(65535) == v445 {
		goto L173
	} else {
		goto L174
	}
L172:
	;
	goto L171
L173:
	;
	F___wrap_free(m, v441)
	mBase = m.M
	goto L169
L174:
	;
	goto L175
L175:
	;
	F___unlock(m, v443)
	mBase = m.M
	goto L169
L176:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 4, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 8, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 12, 4)))
	v481 = F_socket(m, v478, v479, v480)
	mBase = m.M
	if v481 == int32(-1) {
		goto L179
	} else {
		goto L180
	}
L177:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 268, 4)))
	v611 = v607
	v612 = int32(0)
	goto L220
L178:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 28, 4)))
	if v606 != 0 {
		v461 = v606
		v469 = v605
		goto L176
	} else {
		goto L218
	}
L179:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 4)))
	v604 = v484
	v605 = v469
	goto L178
L180:
	;
	goto L181
L181:
	;
	v487 = F_vio_new(m, v481, int32(1), int32(2))
	mBase = m.M
	v488 = m.ExcPending
	if v488 != 0 {
		goto L50
	} else {
		goto L182
	}
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v487
	if v487 == int32(0) {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v492 = int32(2008)
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	if l0 != 0 {
		goto L187
	} else {
		goto L188
	}
L184:
	;
	goto L185
L185:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 20, 4)))
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 16, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	if base.Ui32(v558-int32(2147484)) < base.Ui32(int32(-2147483)) {
		goto L203
	} else {
		goto L204
	}
L186:
	;
	v528 = F___wrap_close(m, v481)
	mBase = m.M
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 268, 4)))
	v533 = v529
	v534 = int32(0)
	goto L197
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v492
	goto L191
L188:
	;
	goto L189
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456944, 0, 4))) = v492
	goto L194
L191:
	;
	goto L192
L192:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548416, 0, 4)))
	v509 = F_strcpy(m, l0+int32(95), v508)
	mBase = m.M
	v512 = F_strcpy(m, l0+int32(607), v494)
	mBase = m.M
	goto L186
L194:
	;
	goto L195
L195:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548416, 0, 4)))
	v527 = F_strcpy(m, int32(27456960), v526)
	mBase = m.M
	goto L186
L196:
	;
	goto L44
L197:
	;
	v538 = v534 + int32(1)
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 28, 4)))
	if v539 != 0 {
		v533 = v539
		v534 = v538
		goto L197
	} else {
		goto L199
	}
L198:
	;
	v540 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 68, 2))))
	v543 = v533 + v540*int32(-80)
	v545 = v543 - int32(-64)
	F___lock(m, v545)
	mBase = m.M
	v547 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 70, 2))))
	v548 = v547 - v538
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 70, 2))) = uint16(v548)
	if v538&int32(65535) == v547 {
		goto L200
	} else {
		goto L201
	}
L199:
	;
	goto L198
L200:
	;
	F___wrap_free(m, v543)
	mBase = m.M
	goto L196
L201:
	;
	goto L202
L202:
	;
	F___unlock(m, v545)
	mBase = m.M
	goto L196
L203:
	;
	v565 = int32(-1)
	goto L205
L204:
	;
	v565 = v558 * int32(1000)
	goto L205
L205:
	;
	v566 = F_vio_socket_connect(m, v487, v555, v556, v565)
	mBase = m.M
	v567 = m.ExcPending
	if v567 != 0 {
		goto L50
	} else {
		goto L206
	}
L206:
	;
	if v566 == int32(0) {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 268, 4)))
	v574 = v570
	v575 = int32(0)
	goto L211
L208:
	;
	goto L209
L209:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 4)))
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 160, 4)))
	m.T0[v598].(func(*base.Module, int32))(m, v597)
	mBase = m.M
	v600 = m.ExcPending
	if v600 != 0 {
		goto L50
	} else {
		goto L217
	}
L210:
	;
	goto L159
L211:
	;
	v579 = v575 + int32(1)
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 28, 4)))
	if v580 != 0 {
		v574 = v580
		v575 = v579
		goto L211
	} else {
		goto L213
	}
L212:
	;
	v581 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 68, 2))))
	v584 = v574 + v581*int32(-80)
	v586 = v584 - int32(-64)
	F___lock(m, v586)
	mBase = m.M
	v588 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 70, 2))))
	v589 = v588 - v579
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 70, 2))) = uint16(v589)
	if v579&int32(65535) == v588 {
		goto L214
	} else {
		goto L215
	}
L213:
	;
	goto L212
L214:
	;
	F___wrap_free(m, v584)
	mBase = m.M
	goto L210
L215:
	;
	goto L216
L216:
	;
	F___unlock(m, v586)
	mBase = m.M
	goto L210
L217:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	v604 = v596
	v605 = v566
	goto L178
L218:
	;
	goto L177
L219:
	;
	if v481 != int32(-1) {
		goto L164
	} else {
		goto L226
	}
L220:
	;
	v616 = v612 + int32(1)
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 28, 4)))
	if v617 != 0 {
		v611 = v617
		v612 = v616
		goto L220
	} else {
		goto L222
	}
L221:
	;
	v618 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 68, 2))))
	v621 = v611 + v618*int32(-80)
	v623 = v621 - int32(-64)
	F___lock(m, v623)
	mBase = m.M
	v625 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 70, 2))))
	v626 = v625 - v616
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 70, 2))) = uint16(v626)
	if v616&int32(65535) == v625 {
		goto L223
	} else {
		goto L224
	}
L222:
	;
	goto L221
L223:
	;
	F___wrap_free(m, v621)
	mBase = m.M
	goto L219
L224:
	;
	goto L225
L225:
	;
	F___unlock(m, v623)
	mBase = m.M
	goto L219
L226:
	;
	v645 = v604
	goto L165
L227:
	;
	goto L44
L228:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 128, 4))) = v384
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 132, 4))) = v604
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548396, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2003), v672, v674, v117+int32(128))
	mBase = m.M
	v678 = m.ExcPending
	if v678 != 0 {
		goto L50
	} else {
		goto L229
	}
L229:
	;
	goto L44
L230:
	;
	goto L44
L231:
	;
	v701 = v384
	v705 = v404
	v706 = int32(0)
	v709 = v694
	v712 = v117 + int32(384)
	goto L91
L232:
	;
	v728 = F_my_net_init(m, l0, v709, v726, int32(0))
	mBase = m.M
	v729 = m.ExcPending
	if v729 != 0 {
		goto L50
	} else {
		goto L233
	}
L233:
	;
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v728 == int32(0) {
		goto L89
	} else {
		goto L234
	}
L234:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 160, 4)))
	m.T0[v733].(func(*base.Module, int32))(m, v730)
	mBase = m.M
	v735 = m.ExcPending
	if v735 != 0 {
		goto L50
	} else {
		goto L235
	}
L235:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2008)
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548416, 0, 4)))
	v746 = F___stpcpy(m, l0+int32(95), v745)
	mBase = m.M
	goto L236
L236:
	;
	v749 = F___stpcpy(m, l0+int32(607), v741)
	mBase = m.M
	goto L237
L237:
	;
	goto L44
L238:
	;
	v784 = F___stpcpy(m, l0+int32(607), v776)
	mBase = m.M
	goto L239
L239:
	;
	goto L44
L240:
	;
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 764, 4)))
	if v789 != 0 {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	F_my_net_set_read_timeout(m, l0, v789)
	mBase = m.M
	v791 = m.ExcPending
	if v791 != 0 {
		goto L50
	} else {
		goto L244
	}
L242:
	;
	goto L243
L243:
	;
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4)))
	if v792 != 0 {
		goto L245
	} else {
		goto L246
	}
L244:
	;
	goto L243
L245:
	;
	F_my_net_set_write_timeout(m, l0, v792)
	mBase = m.M
	v794 = m.ExcPending
	if v794 != 0 {
		goto L50
	} else {
		goto L248
	}
L246:
	;
	goto L247
L247:
	;
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
	if v795 != 0 {
		goto L249
	} else {
		goto L250
	}
L248:
	;
	goto L247
L249:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v795
	goto L251
L250:
	;
	goto L251
L251:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4))) = int32(10)
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(760))), 0, 4)))
	if v801 == int32(0) {
		goto L252
	} else {
		goto L253
	}
L252:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 224, 4))) = int32(0)
	v836 = F_cli_safe_read_reallen(m, l0, v117+int32(224))
	mBase = m.M
	v837 = m.ExcPending
	if v837 != 0 {
		goto L50
	} else {
		goto L260
	}
L253:
	;
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(int32(2147483)) < base.Ui32(v801) {
		goto L254
	} else {
		goto L255
	}
L254:
	;
	v811 = int32(-1)
	goto L256
L255:
	;
	v811 = v801 * int32(1000)
	goto L256
L256:
	;
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 228, 4)))
	v813 = m.T0[v812].(func(*base.Module, int32, int32, int32) int32)(m, v804, int32(0), v811)
	mBase = m.M
	v814 = m.ExcPending
	if v814 != 0 {
		goto L50
	} else {
		goto L257
	}
L257:
	;
	if int32(0) < v813 {
		goto L252
	} else {
		goto L258
	}
L258:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 112, 4))) = int32(8455208)
	v819 = m.G1
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4))) = v820
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548604, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2013), v824, v826, v117+int32(112))
	mBase = m.M
	v830 = m.ExcPending
	if v830 != 0 {
		goto L50
	} else {
		goto L259
	}
L259:
	;
	goto L44
L260:
	;
	if v836 == int32(-1) {
		goto L261
	} else {
		goto L262
	}
L261:
	;
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v840 != int32(2013) {
		goto L44
	} else {
		goto L264
	}
L262:
	;
	goto L263
L263:
	;
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v858 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4))) = v858
	if v858 != int32(10) {
		goto L266
	} else {
		goto L267
	}
L264:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16, 4))) = int32(8455249)
	v845 = m.G1
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v845)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 20, 4))) = v846
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548604, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2013), v850, v852, v117+int32(16))
	mBase = m.M
	v856 = m.ExcPending
	if v856 != 0 {
		goto L50
	} else {
		goto L265
	}
L265:
	;
	goto L44
L266:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 96, 4))) = v858
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 100, 4))) = int32(10)
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548412, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2007), v867, v869, v117+int32(96))
	mBase = m.M
	v873 = m.ExcPending
	if v873 != 0 {
		goto L50
	} else {
		goto L269
	}
L267:
	;
	goto L268
L268:
	;
	v875 = v857 + int32(1)
	v876 = F_strlen(m, v875)
	mBase = m.M
	v877 = v876 + v875
	goto L270
L269:
	;
	goto L44
L270:
	;
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 1, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 720, 4))) = v878
	v880 = v857 + v836
	if base.Ui32(v877+int32(15)) <= base.Ui32(v880) {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v884 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 14, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4))) = v884
	goto L273
L272:
	;
	goto L273
L273:
	;
	if base.Ui32(v880) < base.Ui32(v877+int32(32)) {
		v938 = v857
		goto L274
	} else {
		goto L275
	}
L274:
	;
	v939 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 868, 1))))
	if v939 == int32(0) {
		goto L287
	} else {
		goto L288
	}
L275:
	;
	v889 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 16, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 4))) = v889
	v891 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 17, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v891
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4)))
	v894 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 19, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4))) = v893 | v894<<(uint(int32(16))%32)
	v899 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 21, 1))))
	if int32(0) <= v899 {
		v938 = v899
		goto L274
	} else {
		goto L276
	}
L276:
	;
	v902 = int32(2027)
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	if l0 != 0 {
		goto L278
	} else {
		goto L279
	}
L277:
	;
	goto L44
L278:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v902
	goto L282
L279:
	;
	goto L280
L280:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456944, 0, 4))) = v902
	goto L285
L282:
	;
	goto L283
L283:
	;
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548492, 0, 4)))
	v919 = F_strcpy(m, l0+int32(95), v918)
	mBase = m.M
	v922 = F_strcpy(m, l0+int32(607), v904)
	mBase = m.M
	goto L277
L285:
	;
	goto L286
L286:
	;
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548492, 0, 4)))
	v937 = F_strcpy(m, int32(27456960), v936)
	mBase = m.M
	goto L277
L287:
	;
	v984 = F_mysql_init_character_set(m, l0)
	mBase = m.M
	v985 = m.ExcPending
	if v985 != 0 {
		goto L50
	} else {
		goto L301
	}
L288:
	;
	v942 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))))
	if v942 == int32(0) {
		goto L287
	} else {
		goto L289
	}
L289:
	;
	v945 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 737, 1))))
	if v945&int32(128) != 0 {
		goto L287
	} else {
		goto L290
	}
L290:
	;
	v948 = int32(2049)
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	if l0 != 0 {
		goto L292
	} else {
		goto L293
	}
L291:
	;
	goto L44
L292:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v948
	goto L296
L293:
	;
	goto L294
L294:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456944, 0, 4))) = v948
	goto L299
L296:
	;
	goto L297
L297:
	;
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548580, 0, 4)))
	v965 = F_strcpy(m, l0+int32(95), v964)
	mBase = m.M
	v968 = F_strcpy(m, l0+int32(607), v950)
	mBase = m.M
	goto L291
L299:
	;
	goto L300
L300:
	;
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548580, 0, 4)))
	v983 = F_strcpy(m, int32(27456960), v982)
	mBase = m.M
	goto L291
L301:
	;
	if v984 != 0 {
		goto L44
	} else {
		goto L302
	}
L302:
	;
	v987 = l0 + int32(636)
	v989 = l0 + int32(624)
	v991 = l0 + int32(644)
	v993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457480, 0, 4)))
	v994 = F_strlen(m, v712)
	mBase = m.M
	v995 = int32(1)
	v997 = F_strlen(m, v701)
	mBase = m.M
	if v706 != 0 {
		goto L303
	} else {
		goto L304
	}
L303:
	;
	v1001 = F_strlen(m, v706)
	mBase = m.M
	v1004 = v1001 + int32(1)
	goto L305
L304:
	;
	v1004 = v995
	goto L305
L305:
	;
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v1008 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(80))), 0, 4))) = v1008
	v1013 = l0 + int32(640)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(72))), 0, 4))) = v1013
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(68))), 0, 4))) = v1004
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117-int32(-64))), 0, 4))) = v987
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(76))), 0, 4))) = v877 - v1005 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 60, 4))) = v997 + v995
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 56, 4))) = v989
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 52, 4))) = v994 + v995
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 48, 4))) = v991
	v1034 = F_my_multi_malloc(m, v1008, v117+int32(48))
	mBase = m.M
	v1035 = m.ExcPending
	if v1035 != 0 {
		goto L50
	} else {
		goto L308
	}
L306:
	;
	v1089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 0, 4)))
	v1090 = F___stpcpy(m, v1089, v712)
	mBase = m.M
	goto L324
L307:
	;
	v1053 = int32(2008)
	v1055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	if l0 != 0 {
		goto L315
	} else {
		goto L316
	}
L308:
	;
	if v1034 == int32(0) {
		goto L307
	} else {
		goto L309
	}
L309:
	;
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457480, 0, 4)))
	v1041 = F_my_strdup(m, v171, int32(0))
	mBase = m.M
	v1042 = m.ExcPending
	if v1042 != 0 {
		goto L50
	} else {
		goto L310
	}
L310:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4))) = v1041
	if v1041 == int32(0) {
		goto L307
	} else {
		goto L311
	}
L311:
	;
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457480, 0, 4)))
	v1049 = F_my_strdup(m, v183, int32(0))
	mBase = m.M
	v1050 = m.ExcPending
	if v1050 != 0 {
		goto L50
	} else {
		goto L312
	}
L312:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4))) = v1049
	if v1049 != 0 {
		goto L306
	} else {
		goto L313
	}
L313:
	;
	goto L307
L314:
	;
	goto L44
L315:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v1053
	goto L319
L316:
	;
	goto L317
L317:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456944, 0, 4))) = v1053
	goto L322
L319:
	;
	goto L320
L320:
	;
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548416, 0, 4)))
	v1070 = F_strcpy(m, l0+int32(95), v1069)
	mBase = m.M
	v1073 = F_strcpy(m, l0+int32(607), v1055)
	mBase = m.M
	goto L314
L322:
	;
	goto L323
L323:
	;
	v1087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548416, 0, 4)))
	v1088 = F_strcpy(m, int32(27456960), v1087)
	mBase = m.M
	goto L314
L324:
	;
	v1091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989)), 0, 4)))
	v1092 = F___stpcpy(m, v1091, v701)
	mBase = m.M
	goto L325
L325:
	;
	if v706 != 0 {
		goto L327
	} else {
		goto L328
	}
L326:
	;
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4)))
	v1098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v1101 = F___stpcpy(m, v1097, v1098+int32(1))
	mBase = m.M
	goto L331
L327:
	;
	v1093 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v987)), 0, 4)))
	v1094 = F___stpcpy(m, v1093, v706)
	mBase = m.M
	goto L330
L328:
	;
	goto L329
L329:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v987)), 0, 4))) = int32(0)
	goto L326
L330:
	;
	goto L326
L331:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4))) = v705
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4)))
	if v1103&int32(524288) == int32(0) {
		goto L332
	} else {
		goto L333
	}
L332:
	;
	if base.Ui32(v877+int32(45)) <= base.Ui32(v880) {
		goto L351
	} else {
		goto L352
	}
L333:
	;
	v1108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 0, 4)))
	v1109 = int32(8861960)
	goto L336
L334:
	;
	if v1150-v1152 != 0 {
		goto L332
	} else {
		goto L349
	}
L336:
	;
	goto L337
L337:
	;
	v1116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1108)), 0, 1))))
	if v1116 == int32(0) {
		goto L339
	} else {
		goto L340
	}
L338:
	;
	v1152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1148)), 0, 1))))
	goto L334
L339:
	;
	v1148 = v1109
	v1150 = int32(0)
	goto L338
L340:
	;
	goto L341
L341:
	;
	v1124 = v1108 + int32(1)
	v1125 = v1109
	v1126 = int32(5)
	v1127 = v1116
	goto L343
L342:
	;
	v1148 = v1144
	v1150 = v1146
	goto L338
L343:
	;
	v1129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1125)), 0, 1))))
	if v1127 != v1129 {
		v1144 = v1125
		v1146 = v1127
		goto L342
	} else {
		goto L345
	}
L344:
	;
	v1144 = v1138
	v1146 = int32(0)
	goto L342
L345:
	;
	if v1129 == int32(0) {
		v1144 = v1125
		v1146 = v1127
		goto L342
	} else {
		goto L346
	}
L346:
	;
	if v1126 == int32(0) {
		v1144 = v1125
		v1146 = v1127
		goto L342
	} else {
		goto L347
	}
L347:
	;
	v1135 = int32(1)
	v1138 = v1125 + v1135
	v1139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 0, 1))))
	if v1139 != 0 {
		v1124 = v1124 + v1135
		v1125 = v1138
		v1126 = v1126 - v1135
		v1127 = v1139
		goto L343
	} else {
		goto L348
	}
L348:
	;
	goto L344
L349:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 0, 4))) = v1108 + int32(6)
	goto L332
L350:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4))) = l7
	v1226 = v117 + int32(384)
	v1227 = m.G0
	v1229 = v1227 - int32(16)
	m.G0 = v1229
	v1233 = F_mysql_options(m, l0, int32(34), int32(8637072))
	mBase = m.M
	v1234 = m.ExcPending
	if v1234 != 0 {
		goto L50
	} else {
		goto L368
	}
L351:
	;
	v1167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 5, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 24, 8))) = v1167
	v1170 = v877 + int32(24)
	v1171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 738, 1))))
	if v1171&int32(8) != 0 {
		goto L354
	} else {
		goto L355
	}
L352:
	;
	goto L353
L353:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4))) = v1103 & int32(-32769)
	v1221 = v877 + int32(5)
	v1222 = int32(8660380)
	v1223 = int32(9)
	goto L350
L354:
	;
	v1174 = v1170 + v938
	if base.Ui32(v1174) <= base.Ui32(v880) {
		v1221 = v1170
		v1222 = v1174
		v1223 = v938
		goto L350
	} else {
		goto L357
	}
L355:
	;
	goto L356
L356:
	;
	v1221 = v1170
	v1222 = int32(8660358)
	v1223 = v880 - v1170
	goto L350
L357:
	;
	v1176 = int32(2027)
	v1178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	if l0 != 0 {
		goto L359
	} else {
		goto L360
	}
L358:
	;
	goto L44
L359:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v1176
	goto L363
L360:
	;
	goto L361
L361:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456944, 0, 4))) = v1176
	goto L366
L363:
	;
	goto L364
L364:
	;
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548492, 0, 4)))
	v1193 = F_strcpy(m, l0+int32(95), v1192)
	mBase = m.M
	v1196 = F_strcpy(m, l0+int32(607), v1178)
	mBase = m.M
	goto L358
L366:
	;
	goto L367
L367:
	;
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548492, 0, 4)))
	v1211 = F_strcpy(m, int32(27456960), v1210)
	mBase = m.M
	goto L358
L368:
	;
	v1237 = F_mysql_options(m, l0, int32(34), int32(8470164))
	mBase = m.M
	v1238 = m.ExcPending
	if v1238 != 0 {
		goto L50
	} else {
		goto L369
	}
L369:
	;
	v1241 = F_mysql_options(m, l0, int32(34), int32(8571238))
	mBase = m.M
	v1242 = m.ExcPending
	if v1242 != 0 {
		goto L50
	} else {
		goto L370
	}
L370:
	;
	v1245 = F_mysql_options(m, l0, int32(34), int32(8435119))
	mBase = m.M
	v1246 = m.ExcPending
	if v1246 != 0 {
		goto L50
	} else {
		goto L371
	}
L371:
	;
	v1249 = F_mysql_options(m, l0, int32(34), int32(8665962))
	mBase = m.M
	v1250 = m.ExcPending
	if v1250 != 0 {
		goto L50
	} else {
		goto L372
	}
L372:
	;
	v1253 = F_mysql_options(m, l0, int32(34), int32(8694129))
	mBase = m.M
	v1254 = m.ExcPending
	if v1254 != 0 {
		goto L50
	} else {
		goto L373
	}
L373:
	;
	v1257 = F_mysql_options(m, l0, int32(34), int32(8560267))
	mBase = m.M
	v1258 = m.ExcPending
	if v1258 != 0 {
		goto L50
	} else {
		goto L374
	}
L374:
	;
	F_mysql_options4(m, l0, int32(8637072), int32(8573848))
	mBase = m.M
	v1262 = m.ExcPending
	if v1262 != 0 {
		goto L50
	} else {
		goto L375
	}
L375:
	;
	F_mysql_options4(m, l0, int32(8560267), int32(8813396))
	mBase = m.M
	v1266 = m.ExcPending
	if v1266 != 0 {
		goto L50
	} else {
		goto L376
	}
L376:
	;
	F_mysql_options4(m, l0, int32(8470164), int32(8720227))
	mBase = m.M
	v1270 = m.ExcPending
	if v1270 != 0 {
		goto L50
	} else {
		goto L377
	}
L377:
	;
	F_mysql_options4(m, l0, int32(8571238), int32(8815914))
	mBase = m.M
	v1274 = m.ExcPending
	if v1274 != 0 {
		goto L50
	} else {
		goto L378
	}
L378:
	;
	v1276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
	F_mysql_options4(m, l0, int32(8435119), v1276)
	mBase = m.M
	v1278 = m.ExcPending
	if v1278 != 0 {
		goto L50
	} else {
		goto L379
	}
L379:
	;
	v1279 = F_getpid(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1229)), 0, 4))) = v1279
	v1283 = F_snprintf(m, v1226, int32(676), int32(8428459), v1229)
	mBase = m.M
	v1284 = m.ExcPending
	if v1284 != 0 {
		goto L50
	} else {
		goto L380
	}
L380:
	;
	F_mysql_options4(m, l0, int32(8665962), v1226)
	mBase = m.M
	v1287 = m.ExcPending
	if v1287 != 0 {
		goto L50
	} else {
		goto L381
	}
L381:
	;
	m.G0 = v1229 + int32(16)
	v1291 = m.G0
	v1293 = v1291 - int32(1408)
	m.G0 = v1293
	v1295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
	if v1295 == int32(0) {
		goto L385
	} else {
		goto L386
	}
L382:
	;
	m.G0 = v1293 + int32(1408)
	if v2024 != 0 {
		goto L44
	} else {
		goto L561
	}
L383:
	;
	v2024 = int32(1)
	goto L382
L384:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(0)
	if v1222 != 0 {
		goto L397
	} else {
		goto L398
	}
L385:
	;
	v1311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4)))
	v1313 = v1311 & int32(512)
	if v1313 != 0 {
		goto L391
	} else {
		goto L392
	}
L386:
	;
	v1298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1295)), 4, 4)))
	if v1298 == int32(0) {
		goto L385
	} else {
		goto L387
	}
L387:
	;
	v1301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 738, 1))))
	if v1301&int32(8) == int32(0) {
		goto L385
	} else {
		goto L388
	}
L388:
	;
	v1306 = F_mysql_client_find_plugin(m, l0, v1298)
	mBase = m.M
	v1307 = m.ExcPending
	if v1307 != 0 {
		goto L50
	} else {
		goto L389
	}
L389:
	;
	if v1306 != 0 {
		v1319 = v1306
		v1320 = v1298
		goto L384
	} else {
		goto L390
	}
L390:
	;
	goto L383
L391:
	;
	v1314 = int32(18548680)
	goto L393
L392:
	;
	v1314 = int32(18548740)
	goto L393
L393:
	;
	if v1313 != 0 {
		goto L394
	} else {
		goto L395
	}
L394:
	;
	v1317 = int32(18548688)
	goto L396
L395:
	;
	v1317 = int32(18548748)
	goto L396
L396:
	;
	v1318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317)), 0, 4)))
	v1319 = v1314
	v1320 = v1318
	goto L384
L397:
	;
	v1323 = int32(0)
	v1326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1320)), 0, 1))))
	v1327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222)), 0, 1))))
	if v1327 == v1323 {
		v1350 = v1326
		v1351 = v1327
		goto L401
	} else {
		goto L402
	}
L398:
	;
	v1356 = v1221
	v1358 = v1223
	goto L399
L399:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 1388, 4))) = v1358
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 1384, 4))) = v1356
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 1372, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 1368, 4))) = int32(1939)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 1364, 4))) = int32(1940)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 1360, 4))) = int32(1941)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 1392, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 1380, 4))) = v186
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 1400, 4))) = base.B2i32(v1222 == int32(0))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 1376, 4))) = v1319
	v1377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 52, 4)))
	v1378 = m.T0[v1377].(func(*base.Module, int32, int32) int32)(m, v1293+int32(1360), l0)
	mBase = m.M
	v1379 = m.ExcPending
	if v1379 != 0 {
		goto L50
	} else {
		goto L416
	}
L400:
	;
	if v1352 != 0 {
		goto L408
	} else {
		goto L409
	}
L401:
	;
	v1352 = v1351 - v1350
	goto L400
L402:
	;
	if v1326 != v1327 {
		v1350 = v1326
		v1351 = v1327
		goto L401
	} else {
		goto L403
	}
L403:
	;
	v1331 = int32(1)
	v1335 = v1222 + v1331
	v1336 = v1320 + v1331
	goto L404
L404:
	;
	v1339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1336)), 0, 1))))
	v1340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1335)), 0, 1))))
	if v1340 == int32(0) {
		v1350 = v1339
		v1351 = v1340
		goto L401
	} else {
		goto L406
	}
L405:
	;
	v1350 = v1339
	v1351 = v1340
	goto L401
L406:
	;
	v1343 = int32(1)
	if v1339 == v1340 {
		v1335 = v1335 + v1343
		v1336 = v1336 + v1343
		goto L404
	} else {
		goto L407
	}
L407:
	;
	goto L405
L408:
	;
	v1353 = v1323
	goto L410
L409:
	;
	v1353 = v1221
	goto L410
L410:
	;
	if v1352 != 0 {
		goto L411
	} else {
		goto L412
	}
L411:
	;
	v1355 = int32(0)
	goto L413
L412:
	;
	v1355 = v1223
	goto L413
L413:
	;
	v1356 = v1353
	v1358 = v1355
	goto L399
L414:
	;
	if v1430 == int32(-1) {
		goto L436
	} else {
		goto L437
	}
L415:
	;
	v1429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 1404, 4)))
	v1430 = v1429
	goto L414
L416:
	;
	if int32(0) <= v1378 {
		goto L417
	} else {
		goto L418
	}
L417:
	;
	v1382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v1382 == int32(0) {
		goto L421
	} else {
		goto L422
	}
L418:
	;
	goto L419
L419:
	;
	if v1378 != int32(-1) {
		goto L415
	} else {
		goto L434
	}
L420:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v1378
	v1405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	if base.Ui32(int32(62)) <= base.Ui32(v1378-int32(2000)) {
		goto L429
	} else {
		goto L430
	}
L421:
	;
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v1386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1385)), 0, 1))))
	if v1386 == int32(254) {
		goto L415
	} else {
		goto L424
	}
L422:
	;
	goto L423
L423:
	;
	if v1378 == int32(0) {
		goto L383
	} else {
		goto L428
	}
L424:
	;
	if v1378 != 0 {
		goto L420
	} else {
		goto L425
	}
L425:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2000)
	v1392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v1396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548384, 0, 4)))
	v1397 = F___stpcpy(m, l0+int32(95), v1396)
	mBase = m.M
	goto L426
L426:
	;
	v1400 = F___stpcpy(m, l0+int32(607), v1392)
	mBase = m.M
	goto L427
L427:
	;
	goto L383
L428:
	;
	goto L420
L429:
	;
	v1417 = int32(18548384)
	goto L431
L430:
	;
	v1417 = v1378<<(uint(int32(2))%32) + int32(18540384)
	goto L431
L431:
	;
	v1418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1417)), 0, 4)))
	v1419 = F___stpcpy(m, l0+int32(95), v1418)
	mBase = m.M
	goto L432
L432:
	;
	v1422 = F___stpcpy(m, l0+int32(607), v1405)
	mBase = m.M
	goto L433
L433:
	;
	goto L383
L434:
	;
	v1425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
	v1426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1425)), 24, 4)))
	v1427 = m.T0[v1426].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v1428 = m.ExcPending
	if v1428 != 0 {
		goto L50
	} else {
		goto L435
	}
L435:
	;
	v1430 = v1427
	goto L414
L436:
	;
	v1433 = int32(1)
	v1434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v1434 != int32(2013) {
		v2024 = v1433
		goto L382
	} else {
		goto L439
	}
L437:
	;
	goto L438
L438:
	;
	v1449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v1450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1449)), 0, 1))))
	if v1450 != int32(254) {
		v1587 = v1319
		v1588 = v1430
		goto L441
	} else {
		goto L442
	}
L439:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 0, 4))) = int32(8455138)
	v1439 = m.G1
	v1440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1439)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 4, 4))) = v1440
	v1444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v1446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548604, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2013), v1444, v1446, v1293)
	mBase = m.M
	v1448 = m.ExcPending
	if v1448 != 0 {
		goto L50
	} else {
		goto L440
	}
L440:
	;
	v2024 = v1433
	goto L382
L441:
	;
	v1589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v1590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1589)), 0, 1))))
	if v1590 != 0 {
		goto L383
	} else {
		goto L481
	}
L442:
	;
	if v1430 == int32(1) {
		goto L444
	} else {
		goto L445
	}
L443:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 1388, 4))) = v1471
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 1384, 4))) = v1469
	v1474 = int32(1)
	v1475 = F_mysql_client_find_plugin(m, l0, v1470)
	mBase = m.M
	v1476 = m.ExcPending
	if v1476 != 0 {
		goto L50
	} else {
		goto L447
	}
L444:
	;
	v1469 = l0 + int32(902)
	v1470 = int32(8660380)
	v1471 = int32(21)
	goto L443
L445:
	;
	goto L446
L446:
	;
	v1460 = v1449 + int32(1)
	v1461 = F_strlen(m, v1460)
	mBase = m.M
	v1463 = int32(2)
	v1469 = v1449 + v1461 + v1463
	v1470 = v1460
	v1471 = v1430 - v1461 - v1463
	goto L443
L447:
	;
	if v1475 == int32(0) {
		v2024 = v1474
		goto L382
	} else {
		goto L448
	}
L448:
	;
	v1479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 936, 4)))
	if v1479 == int32(0) {
		goto L449
	} else {
		goto L450
	}
L449:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 1376, 4))) = v1475
	v1496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1475)), 52, 4)))
	v1497 = m.T0[v1496].(func(*base.Module, int32, int32) int32)(m, v1293+int32(1360), l0)
	mBase = m.M
	v1498 = m.ExcPending
	if v1498 != 0 {
		goto L50
	} else {
		goto L453
	}
L450:
	;
	v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1475)), 56, 4)))
	if v1482 != 0 {
		goto L449
	} else {
		goto L451
	}
L451:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 80, 4))) = v1479
	v1486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v1488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548488, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2026), v1486, v1488, v1293+int32(80))
	mBase = m.M
	v1492 = m.ExcPending
	if v1492 != 0 {
		goto L50
	} else {
		goto L452
	}
L452:
	;
	v2024 = v1474
	goto L382
L453:
	;
	if int32(0) <= v1497 {
		goto L454
	} else {
		goto L455
	}
L454:
	;
	if v1497 != 0 {
		goto L457
	} else {
		goto L458
	}
L455:
	;
	goto L456
L456:
	;
	if v1497 == int32(-2) {
		v1587 = v1475
		v1588 = v1430
		goto L441
	} else {
		goto L476
	}
L457:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v1497
	v1503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	if base.Ui32(int32(62)) <= base.Ui32(v1497-int32(2000)) {
		goto L460
	} else {
		goto L461
	}
L458:
	;
	goto L459
L459:
	;
	v1521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v1521 != 0 {
		v2024 = v1474
		goto L382
	} else {
		goto L465
	}
L460:
	;
	v1515 = int32(18548384)
	goto L462
L461:
	;
	v1515 = v1497<<(uint(int32(2))%32) + int32(18540384)
	goto L462
L462:
	;
	v1516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1515)), 0, 4)))
	v1517 = F___stpcpy(m, l0+int32(95), v1516)
	mBase = m.M
	goto L463
L463:
	;
	v1520 = F___stpcpy(m, l0+int32(607), v1503)
	mBase = m.M
	goto L464
L464:
	;
	v2024 = v1474
	goto L382
L465:
	;
	v1522 = int32(2000)
	v1524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	if l0 != 0 {
		goto L467
	} else {
		goto L468
	}
L466:
	;
	v2024 = v1474
	goto L382
L467:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v1522
	goto L471
L468:
	;
	goto L469
L469:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456944, 0, 4))) = v1522
	goto L474
L471:
	;
	goto L472
L472:
	;
	v1538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548384, 0, 4)))
	v1539 = F_strcpy(m, l0+int32(95), v1538)
	mBase = m.M
	v1542 = F_strcpy(m, l0+int32(607), v1524)
	mBase = m.M
	goto L466
L474:
	;
	goto L475
L475:
	;
	v1556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548384, 0, 4)))
	v1557 = F_strcpy(m, int32(27456960), v1556)
	mBase = m.M
	goto L466
L476:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 208, 4))) = int32(0)
	v1564 = F_cli_safe_read_reallen(m, l0, v1293+int32(208))
	mBase = m.M
	v1565 = m.ExcPending
	if v1565 != 0 {
		goto L50
	} else {
		goto L477
	}
L477:
	;
	if v1564 != int32(-1) {
		v1587 = v1475
		v1588 = v1564
		goto L441
	} else {
		goto L478
	}
L478:
	;
	v1568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v1568 != int32(2013) {
		v2024 = v1474
		goto L382
	} else {
		goto L479
	}
L479:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 64, 4))) = int32(8556203)
	v1573 = m.G1
	v1574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 68, 4))) = v1574
	v1578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v1580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548604, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2013), v1578, v1580, v1293-int32(-64))
	mBase = m.M
	v1584 = m.ExcPending
	if v1584 != 0 {
		goto L50
	} else {
		goto L480
	}
L480:
	;
	v2024 = v1474
	goto L382
L481:
	;
	v1591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 936, 4)))
	if v1591 == int32(0) {
		goto L482
	} else {
		goto L483
	}
L482:
	;
	v2024 = int32(0)
	goto L382
L483:
	;
	goto L484
L484:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 208, 4))) = v1589 + int32(1)
	v1599 = v1293 + int32(208)
	v1602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1599)), 0, 4)))
	v1603 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1602)), 0, 1))))
	if base.Ui32(v1603) <= base.Ui32(int32(250)) {
		goto L486
	} else {
		goto L487
	}
L485:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = v1634
	v1637 = v1293 + int32(208)
	v1640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1637)), 0, 4)))
	v1641 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1640)), 0, 1))))
	if base.Ui32(v1641) <= base.Ui32(int32(250)) {
		goto L494
	} else {
		goto L495
	}
L486:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1599)), 0, 4))) = v1602 + int32(1)
	v1609 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1602)), 0, 1))))
	v1634 = v1609
	goto L485
L487:
	;
	goto L488
L488:
	;
	switch v1603 - int32(251) {
	case 0:
		goto L492
	case 1:
		goto L491
	case 2:
		goto L490
	default:
		goto L489
	}
L489:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1599)), 0, 4))) = v1602 + int32(9)
	v1633 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1602)), 1, 8)))
	v1634 = v1633
	goto L485
L490:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1599)), 0, 4))) = v1602 + int32(4)
	v1623 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1602)), 1, 2))))
	v1626 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1602+int32(3))), 0, 1))))
	v1634 = v1623 | v1626<<(uint(int64(16))%64)
	goto L485
L491:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1599)), 0, 4))) = v1602 + int32(3)
	v1619 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1602)), 1, 2))))
	v1634 = v1619
	goto L485
L492:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1599)), 0, 4))) = v1602 + int32(1)
	v1634 = int64(4294967295)
	goto L485
L493:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 8))) = v1672
	v1674 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4))))
	if v1674&int64(512) != int64(0) {
		goto L503
	} else {
		goto L504
	}
L494:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1637)), 0, 4))) = v1640 + int32(1)
	v1647 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1640)), 0, 1))))
	v1672 = v1647
	goto L493
L495:
	;
	goto L496
L496:
	;
	switch v1641 - int32(251) {
	case 0:
		goto L500
	case 1:
		goto L499
	case 2:
		goto L498
	default:
		goto L497
	}
L497:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1637)), 0, 4))) = v1640 + int32(9)
	v1671 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1640)), 1, 8)))
	v1672 = v1671
	goto L493
L498:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1637)), 0, 4))) = v1640 + int32(4)
	v1661 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1640)), 1, 2))))
	v1664 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1640+int32(3))), 0, 1))))
	v1672 = v1661 | v1664<<(uint(int64(16))%64)
	goto L493
L499:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1637)), 0, 4))) = v1640 + int32(3)
	v1657 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1640)), 1, 2))))
	v1672 = v1657
	goto L493
L500:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1637)), 0, 4))) = v1640 + int32(1)
	v1672 = int64(4294967295)
	goto L493
L501:
	;
	v1704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(v1704+v1588) <= base.Ui32(v1703) {
		goto L507
	} else {
		goto L508
	}
L502:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 208, 4))) = v1701
	v1703 = v1701
	goto L501
L503:
	;
	v1679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 208, 4)))
	v1680 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1679)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v1680
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 208, 4))) = v1679 + int32(2)
	v1685 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1679)), 2, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v1685
	v1701 = v1679 + int32(4)
	goto L502
L504:
	;
	goto L505
L505:
	;
	v1689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 208, 4)))
	if v1674&int64(8192) == int64(0) {
		v1703 = v1689
		goto L501
	} else {
		goto L506
	}
L506:
	;
	v1694 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1689)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v1694
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = int32(0)
	v1701 = v1689 + int32(2)
	goto L502
L507:
	;
	v1748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4)))
	if v1748 == int32(0) {
		goto L518
	} else {
		goto L519
	}
L508:
	;
	v1708 = v1293 + int32(208)
	v1711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1708)), 0, 4)))
	v1712 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1711)), 0, 1))))
	if base.Ui32(v1712) <= base.Ui32(int32(250)) {
		goto L510
	} else {
		goto L511
	}
L509:
	;
	if v1743 == int32(0) {
		goto L507
	} else {
		goto L517
	}
L510:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1708)), 0, 4))) = v1711 + int32(1)
	v1718 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1711)), 0, 1))))
	v1743 = v1718
	goto L509
L511:
	;
	goto L512
L512:
	;
	switch v1712 - int32(251) {
	case 0:
		goto L516
	case 1:
		goto L515
	case 2:
		goto L514
	default:
		goto L513
	}
L513:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1708)), 0, 4))) = v1711 + int32(9)
	v1742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1711)), 1, 4)))
	v1743 = v1742
	goto L509
L514:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1708)), 0, 4))) = v1711 + int32(4)
	v1732 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1711)), 1, 2))))
	v1735 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1711+int32(3))), 0, 1))))
	v1743 = v1732 | v1735<<(uint(int32(16))%32)
	goto L509
L515:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1708)), 0, 4))) = v1711 + int32(3)
	v1728 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1711)), 1, 2))))
	v1743 = v1728
	goto L509
L516:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1708)), 0, 4))) = v1711 + int32(1)
	v1743 = int32(-1)
	goto L509
L517:
	;
	v1746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 208, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v1746
	goto L507
L518:
	;
	v2005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 936, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 16, 4))) = v2005
	v2009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v2011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548488, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2026), v2009, v2011, v1293+int32(16))
	mBase = m.M
	v2015 = m.ExcPending
	if v2015 != 0 {
		goto L50
	} else {
		goto L560
	}
L519:
	;
	v1751 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1748)), 0, 1))))
	if v1751 != int32(1) {
		goto L518
	} else {
		goto L520
	}
L520:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 172, 4))) = int32(1024)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 168, 4))) = int32(128)
	v1758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 236, 4)))
	v1760 = F_wolfSSL_get_peer_certificate(m, v1759)
	mBase = m.M
	v1761 = m.ExcPending
	if v1761 != 0 {
		goto L50
	} else {
		goto L521
	}
L521:
	;
	v1763 = F_wolfSSL_EVP_get_digestbyname(m, int32(8810609))
	mBase = m.M
	v1765 = v1293 + int32(1232)
	v1767 = v1293 + int32(168)
	v1771 = m.G0
	v1773 = v1771 - int32(16)
	m.G0 = v1773
	if v1760 == int32(0) {
		goto L523
	} else {
		goto L524
	}
L522:
	;
	F_wolfSSL_X509_free(m, v1760)
	mBase = m.M
	v1812 = m.ExcPending
	if v1812 != 0 {
		goto L50
	} else {
		goto L532
	}
L523:
	;
	m.G0 = v1773 + int32(16)
	goto L522
L524:
	;
	if v1763 == int32(0) {
		goto L523
	} else {
		goto L525
	}
L525:
	;
	v1779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1760)), 152, 4)))
	if v1779 == int32(0) {
		goto L523
	} else {
		goto L526
	}
L526:
	;
	v1782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1779)), 8, 4)))
	v1783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1779)), 0, 4)))
	v1784 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1773)), 12, 4))) = v1784
	if v1765 == v1784 {
		goto L523
	} else {
		goto L527
	}
L527:
	;
	if v1783 == int32(0) {
		goto L523
	} else {
		goto L528
	}
L528:
	;
	v1794 = F_wolfSSL_EVP_get_hashinfo(m, v1763, v1773+int32(12), v1773+int32(8))
	mBase = m.M
	if v1794 == int32(0) {
		goto L523
	} else {
		goto L529
	}
L529:
	;
	v1797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1773)), 12, 4)))
	v1798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1773)), 8, 4)))
	v1799 = F_wc_Hash(m, v1797, v1783, v1782, v1765, v1798)
	mBase = m.M
	if v1799 != 0 {
		goto L523
	} else {
		goto L530
	}
L530:
	;
	if v1767 == int32(0) {
		goto L523
	} else {
		goto L531
	}
L531:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1767)), 0, 4))) = v1798
	goto L523
L532:
	;
	v1817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1587)), 56, 4)))
	v1818 = m.T0[v1817].(func(*base.Module, int32, int32, int32) int32)(m, l0, v1293+int32(208), v1293+int32(172))
	mBase = m.M
	v1819 = m.ExcPending
	if v1819 != 0 {
		goto L50
	} else {
		goto L533
	}
L533:
	;
	v1820 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293+int32(56))), 0, 4))) = v1820
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 44, 4))) = int32(20)
	v1829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293+int32(52))), 0, 4))) = v1829
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 40, 4))) = l0 + int32(902)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293+int32(48))), 0, 4))) = v1293 + int32(1232)
	v1839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 172, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 36, 4))) = v1839
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 32, 4))) = v1293 + int32(208)
	v1850 = m.G0
	v1852 = v1850 - int32(128)
	m.G0 = v1852
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 124, 4))) = v1293 + int32(32)
	v1857 = F_wc_InitSha256(m, v1852+int32(12))
	mBase = m.M
	v1858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 124, 4))) = v1858 + int32(4)
	v1862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1858)), 0, 4)))
	if v1862 != 0 {
		goto L535
	} else {
		goto L536
	}
L534:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = int32(0)
	goto L543
L535:
	;
	v1864 = v1858
	v1866 = v1862
	goto L538
L536:
	;
	goto L537
L537:
	;
	v1885 = F_wc_Sha256Final(m, v1852+int32(12), v1293+int32(176))
	mBase = m.M
	m.G0 = v1852 + int32(128)
	goto L534
L538:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 124, 4))) = v1864 + int32(8)
	v1872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1864)), 4, 4)))
	v1873 = F_wc_Sha256Update(m, v1852+int32(12), v1866, v1872)
	mBase = m.M
	v1874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 124, 4))) = v1874 + int32(4)
	v1878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1874)), 0, 4)))
	if v1878 != 0 {
		v1864 = v1874
		v1866 = v1878
		goto L538
	} else {
		goto L540
	}
L539:
	;
	goto L537
L540:
	;
	goto L539
L541:
	;
	v1975 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1748+int32(1))), 0, 1))))
	v1976 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293+int32(96))), 0, 1))))
	if v1976 == int32(0) {
		v1999 = v1975
		v2000 = v1976
		goto L552
	} else {
		goto L553
	}
L542:
	;
	v1967 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1959)), 0, 1))) = uint8(v1967)
	goto L541
L543:
	;
	goto L545
L545:
	;
	goto L546
L546:
	;
	goto L547
L547:
	;
	v1922 = v1293 + int32(96)
	v1925 = v1293 + int32(176)
	goto L548
L548:
	;
	v1926 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925)), 0, 1))))
	v1927 = int32(4)
	v1929 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1926)>>(uint(v1927)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1922)), 0, 1))) = uint8(v1929)
	v1931 = int32(1)
	v1933 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925)), 0, 1))))
	v1934 = int32(15)
	v1936 = int32(9690384)
	v1938 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1933&v1934+v1936)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1922+v1931)), 0, 1))) = uint8(v1938)
	v1940 = int32(2)
	v1943 = v1925 + v1931
	v1944 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1943)), 0, 1))))
	v1947 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1944)>>(uint(v1927)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1922+v1940)), 0, 1))) = uint8(v1947)
	v1951 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1943)), 0, 1))))
	v1956 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1951&v1934+v1936)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1922+int32(3))), 0, 1))) = uint8(v1956)
	v1959 = v1922 + v1927
	v1961 = v1925 + v1940
	if v1961 != v1293+int32(208) {
		v1922 = v1959
		v1925 = v1961
		goto L548
	} else {
		goto L550
	}
L549:
	;
	goto L542
L550:
	;
	goto L549
L551:
	;
	if v2000-v1999 == int32(0) {
		v2024 = v1820
		goto L382
	} else {
		goto L559
	}
L552:
	;
	goto L551
L553:
	;
	if v1975 != v1976 {
		v1999 = v1975
		v2000 = v1976
		goto L552
	} else {
		goto L554
	}
L554:
	;
	v1984 = v1293 + int32(97)
	v1985 = v1748 + int32(2)
	goto L555
L555:
	;
	v1988 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1985)), 0, 1))))
	v1989 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1984)), 0, 1))))
	if v1989 == int32(0) {
		v1999 = v1988
		v2000 = v1989
		goto L552
	} else {
		goto L557
	}
L556:
	;
	v1999 = v1988
	v2000 = v1989
	goto L552
L557:
	;
	v1992 = int32(1)
	if v1988 == v1989 {
		v1984 = v1984 + v1992
		v1985 = v1985 + v1992
		goto L555
	} else {
		goto L558
	}
L558:
	;
	goto L556
L559:
	;
	goto L518
L560:
	;
	goto L383
L561:
	;
	v2032 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 1))))
	if v2032&int32(32) != 0 {
		goto L562
	} else {
		goto L563
	}
L562:
	;
	v2035 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))) = uint8(v2035)
	goto L564
L563:
	;
	goto L564
L564:
	;
	if v186 == int32(0) {
		goto L565
	} else {
		goto L566
	}
L565:
	;
	v2061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v2061 == int32(0) {
		v2300 = l0
		goto L37
	} else {
		goto L572
	}
L566:
	;
	v2039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4)))
	if v2039 != 0 {
		goto L565
	} else {
		goto L567
	}
L567:
	;
	v2040 = F_mysql_select_db(m, l0, v186)
	mBase = m.M
	v2041 = m.ExcPending
	if v2041 != 0 {
		goto L50
	} else {
		goto L568
	}
L568:
	;
	if v2040 == int32(0) {
		goto L565
	} else {
		goto L569
	}
L569:
	;
	v2044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v2044 != int32(2013) {
		goto L44
	} else {
		goto L570
	}
L570:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 32, 4))) = int32(8626967)
	v2049 = m.G1
	v2050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2049)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 36, 4))) = v2050
	v2054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v2056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548604, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2013), v2054, v2056, v117+int32(32))
	mBase = m.M
	v2060 = m.ExcPending
	if v2060 != 0 {
		goto L50
	} else {
		goto L571
	}
L571:
	;
	goto L44
L572:
	;
	v2064 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 901, 1))))
	v2065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2061)), 0, 4)))
	v2066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2061)), 4, 4)))
	v2067 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 901, 1))) = uint8(v2067)
	if v2066 != 0 {
		goto L573
	} else {
		goto L574
	}
L573:
	;
	v2074 = v2065
	goto L576
L574:
	;
	goto L575
L575:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 901, 1))) = uint8(v2064)
	v2300 = l0
	goto L37
L576:
	;
	v2095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2074)), 0, 4)))
	v2096 = F_strlen(m, v2095)
	mBase = m.M
	v2097 = F_mysql_real_query(m, l0, v2095, v2096)
	mBase = m.M
	v2098 = m.ExcPending
	if v2098 != 0 {
		goto L50
	} else {
		goto L578
	}
L577:
	;
	goto L575
L578:
	;
	if v2097 != 0 {
		goto L44
	} else {
		goto L579
	}
L579:
	;
	goto L580
L580:
	;
	v2122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4)))
	if v2122 != 0 {
		goto L582
	} else {
		goto L583
	}
L581:
	;
	v2194 = v2074 + int32(4)
	if base.Ui32(v2194) < base.Ui32(v2065+v2066<<(uint(int32(2))%32)) {
		v2074 = v2194
		goto L576
	} else {
		goto L609
	}
L582:
	;
	v2123 = F_cli_use_result(m, l0)
	mBase = m.M
	v2124 = m.ExcPending
	if v2124 != 0 {
		goto L50
	} else {
		goto L585
	}
L583:
	;
	goto L584
L584:
	;
	v2130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4)))
	if v2130 != 0 {
		goto L589
	} else {
		goto L590
	}
L585:
	;
	if v2123 == int32(0) {
		goto L44
	} else {
		goto L586
	}
L586:
	;
	F_mysql_free_result(m, v2123)
	mBase = m.M
	v2128 = m.ExcPending
	if v2128 != 0 {
		goto L50
	} else {
		goto L587
	}
L587:
	;
	goto L584
L588:
	;
	if int32(0) < v2188 {
		goto L44
	} else {
		goto L607
	}
L589:
	;
	v2131 = int32(2014)
	v2133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	if l0 != 0 {
		goto L593
	} else {
		goto L594
	}
L590:
	;
	goto L591
L591:
	;
	v2168 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 95, 1))) = uint8(v2168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v2168
	v2175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548648, 0, 4)))
	v2176 = F_strcpy(m, l0+int32(607), v2175)
	mBase = m.M
	goto L602
L592:
	;
	v2188 = int32(1)
	goto L588
L593:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v2131
	goto L597
L594:
	;
	goto L595
L595:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456944, 0, 4))) = v2131
	goto L600
L597:
	;
	goto L598
L598:
	;
	v2147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548440, 0, 4)))
	v2148 = F_strcpy(m, l0+int32(95), v2147)
	mBase = m.M
	v2151 = F_strcpy(m, l0+int32(607), v2133)
	mBase = m.M
	goto L592
L600:
	;
	goto L601
L601:
	;
	v2165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548440, 0, 4)))
	v2166 = F_strcpy(m, int32(27456960), v2165)
	mBase = m.M
	goto L592
L602:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = int64(-1)
	v2179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 1))))
	if v2179&int32(8) != 0 {
		goto L603
	} else {
		goto L604
	}
L603:
	;
	v2182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
	v2183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2182)), 56, 4)))
	v2184 = m.T0[v2183].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v2185 = m.ExcPending
	if v2185 != 0 {
		goto L50
	} else {
		goto L606
	}
L604:
	;
	v2187 = int32(-1)
	goto L605
L605:
	;
	v2188 = v2187
	goto L588
L606:
	;
	v2187 = v2184
	goto L605
L607:
	;
	if v2188 == int32(0) {
		goto L580
	} else {
		goto L608
	}
L608:
	;
	goto L581
L609:
	;
	goto L577
L610:
	;
	v2245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4)))
	F_my_free(m, v2245)
	mBase = m.M
	v2247 = m.ExcPending
	if v2247 != 0 {
		goto L50
	} else {
		goto L611
	}
L611:
	;
	v2248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4)))
	F_my_free(m, v2248)
	mBase = m.M
	v2250 = m.ExcPending
	if v2250 != 0 {
		goto L50
	} else {
		goto L612
	}
L612:
	;
	v2251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	F_my_free(m, v2251)
	mBase = m.M
	v2253 = m.ExcPending
	if v2253 != 0 {
		goto L50
	} else {
		goto L613
	}
L613:
	;
	v2254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4)))
	F_my_free(m, v2254)
	mBase = m.M
	v2256 = m.ExcPending
	if v2256 != 0 {
		goto L50
	} else {
		goto L614
	}
L614:
	;
	v2257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
	if v2257 == int32(0) {
		goto L615
	} else {
		goto L616
	}
L615:
	;
	v2266 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4))) = v2266
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4))) = v2266
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 8))) = int64(0)
	if l7 < v2266 {
		goto L38
	} else {
		goto L619
	}
L616:
	;
	v2260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2257)), 28, 4)))
	if v2260 == int32(0) {
		goto L615
	} else {
		goto L617
	}
L617:
	;
	m.T0[v2260].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v2264 = m.ExcPending
	if v2264 != 0 {
		goto L50
	} else {
		goto L618
	}
L618:
	;
	goto L615
L619:
	;
	F_mysql_close_free_options(m, l0)
	mBase = m.M
	v2275 = m.ExcPending
	if v2275 != 0 {
		goto L50
	} else {
		goto L620
	}
L620:
	;
	goto L38
L621:
	;
	v2705 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 1))))
	F_free_old_query(m, l0)
	mBase = m.M
	v2707 = m.ExcPending
	if v2707 != 0 {
		goto L50
	} else {
		goto L727
	}
L622:
	;
	if l4 != 0 {
		goto L632
	} else {
		goto L633
	}
L623:
	;
	if v2328 == int32(0) {
		goto L622
	} else {
		goto L626
	}
L624:
	;
	v2335 = v2329
	goto L625
L625:
	;
	F_mysql_read_default_options(m, l0+int32(760), v2335, v2328)
	mBase = m.M
	v2339 = m.ExcPending
	if v2339 != 0 {
		goto L50
	} else {
		goto L627
	}
L626:
	;
	v2335 = int32(8413246)
	goto L625
L627:
	;
	v2340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	F_my_free(m, v2340)
	mBase = m.M
	v2342 = m.ExcPending
	if v2342 != 0 {
		goto L50
	} else {
		goto L628
	}
L628:
	;
	v2343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 4)))
	F_my_free(m, v2343)
	mBase = m.M
	v2345 = m.ExcPending
	if v2345 != 0 {
		goto L50
	} else {
		goto L629
	}
L629:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 8))) = int64(0)
	v2348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	if v2348 == int32(-1) {
		goto L621
	} else {
		goto L630
	}
L630:
	;
	goto L622
L631:
	;
	if l2 != 0 {
		goto L637
	} else {
		goto L638
	}
L632:
	;
	v2352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	if v2352 != 0 {
		v2354 = l4
		goto L631
	} else {
		goto L635
	}
L633:
	;
	goto L634
L634:
	;
	v2353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
	v2354 = v2353
	goto L631
L635:
	;
	goto L634
L636:
	;
	if v2366 != 0 {
		goto L649
	} else {
		goto L650
	}
L637:
	;
	v2355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v2355 != 0 {
		v2366 = l2
		goto L636
	} else {
		goto L640
	}
L638:
	;
	goto L639
L639:
	;
	v2356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 788, 4)))
	if v2356 != 0 {
		goto L641
	} else {
		goto L642
	}
L640:
	;
	goto L639
L641:
	;
	v2357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2356)), 0, 1))))
	if v2357 != 0 {
		v2366 = v2356
		goto L636
	} else {
		goto L644
	}
L642:
	;
	goto L643
L643:
	;
	v2359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8443933, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 1))) = uint8(v2359)
	v2362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8443929, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v2362
	goto L645
L644:
	;
	goto L643
L645:
	;
	v2364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	if v2364 != 0 {
		goto L646
	} else {
		goto L647
	}
L646:
	;
	v2365 = v26
	goto L648
L647:
	;
	v2365 = v2356
	goto L648
L648:
	;
	v2366 = v2365
	goto L636
L649:
	;
	v2368 = v2366
	goto L651
L650:
	;
	v2368 = int32(8951523)
	goto L651
L651:
	;
	v2370 = F_my_strdup(m, v2368, int32(0))
	mBase = m.M
	v2371 = m.ExcPending
	if v2371 != 0 {
		goto L50
	} else {
		goto L652
	}
L652:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4))) = v2370
	v2373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4)))
	v2376 = F_my_malloc(m, int32(512), int32(0))
	mBase = m.M
	v2377 = m.ExcPending
	if v2377 != 0 {
		goto L50
	} else {
		goto L653
	}
L653:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 956, 4))) = v2376
	if v2354 != 0 {
		goto L654
	} else {
		goto L655
	}
L654:
	;
	v2384 = int32(3580429)
	goto L656
L655:
	;
	v2384 = int32(3580421)
	goto L656
L656:
	;
	v2385 = (v2373|l7)&int32(-4104742) | v2384
	v2387 = F__ZL16create_spike_thdmb(m, v2385, int32(0))
	mBase = m.M
	v2388 = m.ExcPending
	if v2388 != 0 {
		goto L50
	} else {
		goto L657
	}
L657:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4))) = v2387
	v2390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2390)), 528, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4))) = v2385
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4))) = int32(27400512)
	v2395 = int32(0)
	F_init_alloc_root(m, v2395, l0+int32(660), int32(8192), v2395, v2395)
	mBase = m.M
	v2402 = m.ExcPending
	if v2402 != 0 {
		goto L50
	} else {
		goto L658
	}
L658:
	;
	v2403 = F_mysql_init_character_set(m, l0)
	mBase = m.M
	v2404 = m.ExcPending
	if v2404 != 0 {
		goto L50
	} else {
		goto L659
	}
L659:
	;
	if v2403 != 0 {
		goto L621
	} else {
		goto L660
	}
L660:
	;
	v2406 = m.G0
	v2408 = v2406 - int32(16)
	m.G0 = v2408
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2408)), 8, 4))) = v2354
	if v2354 != 0 {
		goto L661
	} else {
		goto L662
	}
L661:
	;
	v2411 = F_strlen(m, v2354)
	mBase = m.M
	v2412 = v2411
	goto L663
L662:
	;
	v2412 = int32(0)
	goto L663
L663:
	;
	v2413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4))) = v2413
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2408)), 12, 4))) = v2412
	v2416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4)))
	v2417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	v2418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2417)), 0, 4)))
	v2419 = F__Z23thd_init_client_charsetP3THDj(m, v2416, v2418)
	mBase = m.M
	v2420 = m.ExcPending
	if v2420 != 0 {
		goto L50
	} else {
		goto L664
	}
L664:
	;
	v2421 = int32(0)
	v2422 = m.G0
	v2423 = int32(16)
	v2424 = v2422 - v2423
	m.G0 = v2424
	v2427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2416)), 2484, 4)))
	v2429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v2431 = v2424 + int32(12)
	v2432 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, v2421, v2427, v2429, v2431)
	mBase = m.M
	v2433 = int32(1)
	v2434 = v2432 ^ v2433
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2416)), 10456, 1))) = uint8(v2434)
	v2437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2416)), 2484, 4)))
	v2438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2416)), 2500, 4)))
	v2441 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, v2421, v2437, v2438, v2431)
	mBase = m.M
	v2443 = v2441 ^ v2433
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2416)), 10457, 1))) = uint8(v2443)
	v2446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2416)), 2484, 4)))
	v2447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2416)), 2480, 4)))
	v2450 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, v2421, v2446, v2447, v2431)
	mBase = m.M
	v2452 = v2450 ^ v2433
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2416)), 10458, 1))) = uint8(v2452)
	m.G0 = v2424 + v2423
	goto L665
L665:
	;
	v2457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2416)), 7160, 4)))
	v2459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544864, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2457)), 1688, 4))) = v2459
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2457)), 0, 4))) = v2459
	goto L668
L666:
	;
	v2492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4)))
	goto L677
L667:
	;
	goto L666
L668:
	;
	v2466 = v2457 + int32(1041)
	v2467 = v2459
	v2468 = int32(255)
	goto L671
L670:
	;
	v2484 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2475)), 0, 1))) = uint8(v2484)
	goto L667
L671:
	;
	v2470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2467)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2466)), 0, 1))) = uint8(v2470)
	if v2470 == int32(0) {
		goto L667
	} else {
		goto L673
	}
L672:
	;
	goto L670
L673:
	;
	v2474 = int32(1)
	v2475 = v2466 + v2474
	v2479 = v2468 - v2474
	if v2479 != 0 {
		v2466 = v2475
		v2467 = v2467 + v2474
		v2468 = v2479
		goto L671
	} else {
		goto L674
	}
L674:
	;
	goto L672
L675:
	;
	v2519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4)))
	v2521 = F_my_strdup(m, v2519, int32(0))
	mBase = m.M
	v2522 = m.ExcPending
	if v2522 != 0 {
		goto L50
	} else {
		goto L684
	}
L676:
	;
	goto L675
L677:
	;
	v2495 = v2457 + int32(12)
	v2496 = v2492
	v2497 = int32(383)
	goto L680
L679:
	;
	v2513 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2504)), 0, 1))) = uint8(v2513)
	goto L676
L680:
	;
	v2499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2496)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2495)), 0, 1))) = uint8(v2499)
	if v2499 == int32(0) {
		goto L676
	} else {
		goto L682
	}
L681:
	;
	goto L679
L682:
	;
	v2503 = int32(1)
	v2504 = v2495 + v2503
	v2508 = v2497 - v2503
	if v2508 != 0 {
		v2495 = v2504
		v2496 = v2496 + v2503
		v2497 = v2508
		goto L680
	} else {
		goto L683
	}
L683:
	;
	goto L681
L684:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2457)), 1696, 8))) = int64(1099511627775)
	v2525 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2457)), 396, 1))) = uint8(v2525)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2457)), 4, 4))) = v2521
	if v2354 == v2525 {
		goto L686
	} else {
		goto L687
	}
L685:
	;
	v2596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2416)), 1212, 4)))
	F__ZN8Protocol13end_statementEv(m, v2596)
	mBase = m.M
	v2598 = m.ExcPending
	if v2598 != 0 {
		goto L50
	} else {
		goto L709
	}
L686:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2416)), 10064, 8))) = int64(0)
	v2548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2416)), 16248, 4)))
	v2549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2416)), 7536, 4)))
	if v2549 != 0 {
		goto L693
	} else {
		goto L694
	}
L687:
	;
	v2530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2354)), 0, 1))))
	if v2530 == int32(0) {
		goto L686
	} else {
		goto L688
	}
L688:
	;
	v2536 = F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb(m, v2416, v2408+int32(8), int32(0))
	mBase = m.M
	v2537 = m.ExcPending
	if v2537 != 0 {
		goto L50
	} else {
		goto L689
	}
L689:
	;
	if v2536 != 0 {
		v2594 = v2536
		goto L685
	} else {
		goto L690
	}
L690:
	;
	v2538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4)))
	F_my_free(m, v2538)
	mBase = m.M
	v2540 = m.ExcPending
	if v2540 != 0 {
		goto L50
	} else {
		goto L691
	}
L691:
	;
	v2542 = F_my_strdup(m, v2354, int32(0))
	mBase = m.M
	v2543 = m.ExcPending
	if v2543 != 0 {
		goto L50
	} else {
		goto L692
	}
L692:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4))) = v2542
	goto L686
L693:
	;
	v2551 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2548)), 564, 1))))
	if v2551 != 0 {
		v2594 = int32(0)
		goto L685
	} else {
		goto L696
	}
L694:
	;
	goto L695
L695:
	;
	v2554 = int64(0)
	v2558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2548)), 556, 4)))
	switch v2558 - int32(3) {
	case 0:
		goto L701
	default:
		goto L700
	case 2, 3:
		goto L698
	}
L696:
	;
	goto L695
L697:
	;
	v2594 = int32(0)
	goto L685
L698:
	;
	goto L697
L699:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2548)), 544, 8))) = v2554
	goto L707
L700:
	;
	v2569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2548)), 688, 4)))
	v2570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2569)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2548)), 552, 4))) = v2570
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2548)), 536, 8))) = v2554
	v2575 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2548)), 564, 1))))
	if v2575 != 0 {
		goto L702
	} else {
		goto L703
	}
L701:
	;
	v2561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2548)), 688, 4)))
	v2562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2561)), 60, 4)))
	v2563 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2548)), 536, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2548)), 536, 8))) = v2563 + v2554
	v2566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2548)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2548)), 552, 4))) = v2562 + v2566
	goto L699
L702:
	;
	v2576 = int32(3)
	goto L704
L703:
	;
	v2576 = int32(1)
	goto L704
L704:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2548)), 556, 4))) = v2576
	if v2575 == int32(0) {
		goto L699
	} else {
		goto L705
	}
L705:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2548)), 560, 4))) = int32(3)
	goto L699
L707:
	;
	goto L708
L708:
	;
	v2588 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2548+int32(18))), 0, 1))) = uint8(v2588)
	goto L698
L709:
	;
	v2599 = F__ZL21emb_read_query_resultP8st_mysql(m, l0)
	mBase = m.M
	v2600 = m.ExcPending
	if v2600 != 0 {
		goto L50
	} else {
		goto L710
	}
L710:
	;
	m.G0 = v2408 + int32(16)
	if v2594 != 0 {
		goto L621
	} else {
		goto L711
	}
L711:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = int32(2)
	v2606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v2606 == int32(0) {
		goto L712
	} else {
		goto L713
	}
L712:
	;
	v2678 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2678+int32(372))), 0, 4))) = v31
	goto L726
L713:
	;
	v2609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2606)), 4, 4)))
	if v2609 == int32(0) {
		goto L712
	} else {
		goto L714
	}
L714:
	;
	v2612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2606)), 0, 4)))
	v2617 = v2612
	goto L715
L715:
	;
	v2639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2617)), 0, 4)))
	v2640 = F_mysql_query(m, l0, v2639)
	mBase = m.M
	v2641 = m.ExcPending
	if v2641 != 0 {
		goto L50
	} else {
		goto L717
	}
L716:
	;
	goto L712
L717:
	;
	if v2640 != 0 {
		goto L621
	} else {
		goto L718
	}
L718:
	;
	v2642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4)))
	if v2642 != 0 {
		goto L719
	} else {
		goto L720
	}
L719:
	;
	v2643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
	v2644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2643)), 12, 4)))
	v2645 = m.T0[v2644].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v2646 = m.ExcPending
	if v2646 != 0 {
		goto L50
	} else {
		goto L722
	}
L720:
	;
	goto L721
L721:
	;
	v2653 = v2617 + int32(4)
	if base.Ui32(v2653) < base.Ui32(v2612+v2609<<(uint(int32(2))%32)) {
		v2617 = v2653
		goto L715
	} else {
		goto L725
	}
L722:
	;
	if v2645 == int32(0) {
		goto L621
	} else {
		goto L723
	}
L723:
	;
	F_mysql_free_result(m, v2645)
	mBase = m.M
	v2650 = m.ExcPending
	if v2650 != 0 {
		goto L50
	} else {
		goto L724
	}
L724:
	;
	goto L721
L725:
	;
	goto L716
L726:
	;
	v2719 = l0
	goto L2
L727:
	;
	v2708 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 1))) = uint8(v2708)
	F_mysql_close(m, l0)
	mBase = m.M
	v2712 = m.ExcPending
	if v2712 != 0 {
		goto L50
	} else {
		goto L728
	}
L728:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 1))) = uint8(v2705)
	v2714 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2714+int32(372))), 0, 4))) = v31
	goto L729
L729:
	;
	v2719 = v2708
	goto L2
}
func F_mysql_reconnect(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	v6 = m.G0
	v8 = v6 - int32(976)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4)))
	v11 = int32(1)
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 901, 1))))
	if v12 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2006)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v10 & int32(-2)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548408, 0, 4)))
		v29 = F___stpcpy(m, l0+int32(95), v28)
		mBase = m.M
		v32 = F___stpcpy(m, l0+int32(607), v24)
		mBase = m.M
		v147 = v11
		m.G0 = v8 + int32(976)
		return v147
	} else {
		if v10&int32(1) != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2006)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v10 & int32(-2)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548408, 0, 4)))
			v29 = F___stpcpy(m, l0+int32(95), v28)
			mBase = m.M
			v32 = F___stpcpy(m, l0+int32(607), v24)
			mBase = m.M
			v147 = v11
			m.G0 = v8 + int32(976)
			return v147
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4)))
			if v17 != 0 {
				v33 = int32(0)
				v35 = F_mysql_server_init(m, v33, v33)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					if v35 == int32(0) {
						base.MemoryFill(m, v8+int32(8), int32(0), int32(968))
						v46 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 860, 1))) = uint8(v46)
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548656, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 664, 4))) = v49
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548648, 0, 4)))
						v55 = F___stpcpy(m, v8+int32(615), v54)
						mBase = m.M
						v56 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 909, 1))) = uint8(v56)
						v58 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 931, 1))) = uint8(v58)
					} else {
					}
					v61 = v8 + int32(768)
					v63 = l0 + int32(760)
					base.MemoryCopy(m, v61, v63, int32(136))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 8))) = int64(0)
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4)))
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
					v79 = F_mysql_real_connect(m, v8+int32(8), v70, v71, v72, v73, v74, v75, v76|int32(-2147483648))
					mBase = m.M
					v80 = m.ExcPending
					if v80 != 0 {
						return int32(0)
					} else {
						if v79 == int32(0) {
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v83
							v89 = F___stpcpy(m, l0+int32(95), v8+int32(103))
							mBase = m.M
							v94 = F___stpcpy(m, l0+int32(607), v8+int32(615))
							mBase = m.M
							v147 = v11
							m.G0 = v8 + int32(976)
							return v147
						} else {
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16, 4)))
							v99 = F_mysql_set_character_set(m, v8+int32(8), v98)
							mBase = m.M
							v100 = m.ExcPending
							if v100 != 0 {
								return int32(0)
							} else {
								if v99 != 0 {
									base.MemoryFill(m, v61, int32(0), int32(136))
									F_mysql_close(m, v8+int32(8))
									mBase = m.M
									v107 = m.ExcPending
									if v107 != 0 {
										return int32(0)
									} else {
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v108
										v114 = F___stpcpy(m, l0+int32(95), v8+int32(103))
										mBase = m.M
										v119 = F___stpcpy(m, l0+int32(607), v8+int32(615))
										mBase = m.M
										v147 = v11
										m.G0 = v8 + int32(976)
										return v147
									}
								} else {
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
									v121 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v121
									v124 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 909, 1))) = uint8(v124)
									v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 908, 1))) = uint8(v126)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 948, 4))) = v120
									base.MemoryFill(m, v63, v121, int32(136))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 1))) = uint8(v121)
									F_mysql_close(m, l0)
									mBase = m.M
									v135 = m.ExcPending
									if v135 != 0 {
										return int32(0)
									} else {
										base.MemoryCopy(m, l0, v8+int32(8), int32(968))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(0)
										v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v142
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = int64(-1)
										v147 = v121
										m.G0 = v8 + int32(976)
										return v147
									}
								}
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2006)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v10 & int32(-2)
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548408, 0, 4)))
				v29 = F___stpcpy(m, l0+int32(95), v28)
				mBase = m.M
				v32 = F___stpcpy(m, l0+int32(607), v24)
				mBase = m.M
				v147 = v11
				m.G0 = v8 + int32(976)
				return v147
			}
		}
	}
}
func F_mysql_set_character_set(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v309 int32
	_ = v309
	v10 = m.G0
	v12 = v10 - int32(544)
	m.G0 = v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18917104, 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 4)))
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18917104, 0, 4))) = v16
	goto L3
L2:
	;
	goto L3
L3:
	;
	v19 = F_strlen(m, l1)
	mBase = m.M
	if base.Ui32(int32(31)) < base.Ui32(v19) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	m.G0 = v12 + int32(544)
	return v309
L5:
	;
	v309 = int32(0)
	goto L4
L6:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 4)))
	if v295 != 0 {
		goto L69
	} else {
		goto L70
	}
L7:
	;
	v227 = v12 + int32(32)
	v230 = m.G0
	v232 = v230 - int32(48)
	m.G0 = v232
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18917104, 0, 4)))
	if v235 != 0 {
		goto L60
	} else {
		goto L61
	}
L8:
	;
	v24 = F_get_charset_by_csname(m, l1, int32(32), int32(1024))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	if v24 == int32(0) {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 4)))
	if v30 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18917104, 0, 4))) = v15
	goto L14
L13:
	;
	goto L14
L14:
	;
	v33 = m.G0
	v35 = v33 - int32(16)
	m.G0 = v35
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4)))
	if v37 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	m.G0 = v35 + int32(16)
	if base.Ui32(v115) < base.Ui32(int32(40100)) {
		goto L5
	} else {
		goto L30
	}
L16:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if v38 == int32(0) {
		v66 = v37
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2014)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548440, 0, 4)))
	v108 = F___stpcpy(m, l0+int32(95), v107)
	mBase = m.M
	goto L28
L19:
	;
	v75 = F_strtoul(m, v66, v35+int32(12), int32(10))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L9
	} else {
		goto L25
	}
L20:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v48 = v37
	v50 = v38
	goto L21
L21:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(1)+v50&int32(255))), 0, 1))))
	if v57&int32(4) != 0 {
		v66 = v48
		goto L19
	} else {
		goto L23
	}
L22:
	;
	v66 = v61
	goto L19
L23:
	;
	v61 = v48 + int32(1)
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	if v62 != 0 {
		v48 = v61
		v50 = v62
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	v83 = F_strtoul(m, v77+int32(1), v35+int32(12), int32(10))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L9
	} else {
		goto L26
	}
L26:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	v96 = F_strtoul(m, v90+int32(1), v35+int32(12), int32(10))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L9
	} else {
		goto L27
	}
L27:
	;
	v115 = v83*int32(100) + v75*int32(10000) + v96
	goto L15
L28:
	;
	v111 = F___stpcpy(m, l0+int32(607), v103)
	mBase = m.M
	goto L29
L29:
	;
	v115 = int32(0)
	goto L15
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l1
	v133 = F_snprintf(m, v12+int32(32), int32(42), int32(8511985), v12+int32(16))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L9
	} else {
		goto L31
	}
L31:
	;
	v137 = F_strlen(m, v12+int32(32))
	mBase = m.M
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 1))))
	if v138&int32(128) == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v210 = int32(0)
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4, 4)))
	v218 = m.T0[v217].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, int32(3), v210, v210, v12+int32(32), v137, int32(1), v210)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L9
	} else {
		goto L54
	}
L33:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 923, 1))))
	if v143 != int32(1) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 1))))
	if v146|int32(32) != int32(108) {
		goto L32
	} else {
		goto L35
	}
L35:
	;
	v153 = int32(8693309)
	goto L38
L36:
	;
	if v197-v199 != 0 {
		goto L32
	} else {
		goto L53
	}
L38:
	;
	goto L39
L39:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(32))), 0, 1))))
	if v160 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v197 = F_tolower(m, v195)
	mBase = m.M
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))))
	v199 = F_tolower(m, v198)
	mBase = m.M
	goto L36
L41:
	;
	v165 = v12 + int32(33)
	v166 = v153
	v167 = int32(3)
	v168 = v160
	goto L44
L42:
	;
	v187 = v153
	goto L43
L43:
	;
	v193 = v187
	v195 = int32(0)
	goto L40
L44:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
	if v170 == int32(0) {
		v193 = v166
		v195 = v168
		goto L40
	} else {
		goto L46
	}
L45:
	;
	v187 = v182
	goto L43
L46:
	;
	if v167 == int32(0) {
		v193 = v166
		v195 = v168
		goto L40
	} else {
		goto L47
	}
L47:
	;
	if v168 != v170 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v176 = F_tolower(m, v168)
	mBase = m.M
	v177 = F_tolower(m, v170)
	mBase = m.M
	if v176 != v177 {
		v193 = v166
		v195 = v168
		goto L40
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v179 = int32(1)
	v182 = v166 + v179
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))))
	if v183 != 0 {
		v165 = v165 + v179
		v166 = v182
		v167 = v167 - v179
		v168 = v183
		goto L44
	} else {
		goto L52
	}
L51:
	;
	goto L50
L52:
	;
	goto L45
L53:
	;
	v207 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 923, 1))) = uint8(v207)
	goto L32
L54:
	;
	if v218 != 0 {
		goto L6
	} else {
		goto L55
	}
L55:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	v222 = m.T0[v221].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L9
	} else {
		goto L56
	}
L56:
	;
	if v222 != 0 {
		goto L6
	} else {
		goto L57
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4))) = v24
	goto L6
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v12 + int32(32)
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548460, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2019), v281, v283, v12)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L9
	} else {
		goto L68
	}
L59:
	;
	v271 = F_convert_dirname(m, v227, v227)
	mBase = m.M
	m.G0 = v232 + int32(48)
	goto L58
L60:
	;
	v237 = F_strmake(m, v227, v235, int32(511))
	mBase = m.M
	goto L59
L61:
	;
	goto L62
L62:
	;
	v239 = F_test_if_hard_path(m, int32(8630479))
	mBase = m.M
	if v239 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+int32(16))), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 12, 4))) = int32(8824534)
	v263 = int32(8825485)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4))) = v263
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 4))) = int32(8630479)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v263
	v270 = F_strxmov(m, v227, int32(8573857), v232)
	mBase = m.M
	goto L59
L64:
	;
	v244 = F_is_prefix(m, int32(8630479), int32(8573857))
	mBase = m.M
	if v244 == int32(0) {
		goto L63
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 40, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 36, 4))) = int32(8824534)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 32, 4))) = int32(8825485)
	v256 = F_strxmov(m, v227, int32(8630479), v232+int32(32))
	mBase = m.M
	goto L59
L67:
	;
	goto L66
L68:
	;
	goto L6
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18917104, 0, 4))) = v15
	goto L71
L70:
	;
	goto L71
L71:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v309 = v298
	goto L4
}
func F_mysql_ssl_set(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	v7 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 1))) = uint8(v7)
	return int32(0)
}
