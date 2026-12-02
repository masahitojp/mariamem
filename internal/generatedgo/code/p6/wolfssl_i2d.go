package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_i2d_ASN1_BIT_STRING(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	v7 = int32(-1)
	if l0 == int32(0) {
		v210 = v7
		return v210
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v12 != 0 {
			v13 = v10
		} else {
			v13 = int32(1)
		}
		if v13 == int32(0) {
			v210 = v7
			return v210
		} else {
			v23 = int32(1)
			v25 = v12 + v23
			if base.Ui32(v25) < base.Ui32(int32(128)) {
				v94 = v23
			} else {
				if base.Ui32(int32(16777215)) < base.Ui32(v25) {
					v52 = int32(4)
				} else {
					if base.Ui32(int32(65535)) < base.Ui32(v25) {
						v52 = int32(3)
					} else {
						if base.Ui32(v25) < base.Ui32(int32(256)) {
							v51 = int32(1)
						} else {
							v51 = int32(2)
						}
						v52 = v51
					}
				}
				v94 = v52 + int32(1)
			}
			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v100 = v94 + int32(2) + v99
			if l1 != 0 {
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				if v101 != 0 {
					v109 = v101
					v110 = v99
					v111 = int32(0)
					if v109 == v111 {
						v117 = int32(1)
						v119 = v110 + v117
						if base.Ui32(v119) < base.Ui32(int32(128)) {
							v188 = v117
						} else {
							v132 = v117
							v133 = v119
							v134 = v111
							if base.Ui32(int32(16777215)) < base.Ui32(v133) {
								v146 = int32(4)
							} else {
								if base.Ui32(int32(65535)) < base.Ui32(v133) {
									v146 = int32(3)
								} else {
									if base.Ui32(v133) < base.Ui32(int32(256)) {
										v145 = int32(1)
									} else {
										v145 = int32(2)
									}
									v146 = v145
								}
							}
							if v109 == int32(0) {
								v188 = v146 + int32(1)
							} else {
								v150 = v146 | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))) = uint8(v150)
								v152 = v146
								v155 = v132
								for {
									v159 = int32(255)
									v165 = int32(base.Ui32(v133) >> (uint(v152&v159<<(uint(int32(3))%32)-int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v134)), 0, 1))) = uint8(v165)
									v167 = int32(1)
									v168 = v155 + v167
									v170 = v152 - v167
									if v170&v159 != 0 {
										v152 = v170
										v155 = v168
										continue
									} else {
										break
									}
									break
								}
								v176 = v168
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v176+int32(1))), 0, 1))) = uint8(v111)
								v188 = v176
							}
						}
					} else {
						v122 = int32(3)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v122)
						v124 = int32(1)
						v126 = v109 + v124
						v128 = v110 + v124
						if base.Ui32(int32(127)) < base.Ui32(v128) {
							v132 = v124
							v133 = v128
							v134 = v126
							if base.Ui32(int32(16777215)) < base.Ui32(v133) {
								v146 = int32(4)
							} else {
								if base.Ui32(int32(65535)) < base.Ui32(v133) {
									v146 = int32(3)
								} else {
									if base.Ui32(v133) < base.Ui32(int32(256)) {
										v145 = int32(1)
									} else {
										v145 = int32(2)
									}
									v146 = v145
								}
							}
							if v109 == int32(0) {
								v188 = v146 + int32(1)
							} else {
								v150 = v146 | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))) = uint8(v150)
								v152 = v146
								v155 = v132
								for {
									v159 = int32(255)
									v165 = int32(base.Ui32(v133) >> (uint(v152&v159<<(uint(int32(3))%32)-int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v134)), 0, 1))) = uint8(v165)
									v167 = int32(1)
									v168 = v155 + v167
									v170 = v152 - v167
									if v170&v159 != 0 {
										v152 = v170
										v155 = v168
										continue
									} else {
										break
									}
									break
								}
								v176 = v168
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v176+int32(1))), 0, 1))) = uint8(v111)
								v188 = v176
							}
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))) = uint8(v128)
							v176 = v124
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v176+int32(1))), 0, 1))) = uint8(v111)
							v188 = v176
						}
					}
					v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v193 <= int32(0) {
					} else {
						if v193 == int32(0) {
						} else {
							v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							base.MemoryCopy(m, v109+(v188+int32(2)), v199, v193)
						}
					}
					v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v201 != 0 {
						v203 = v201 + v100
					} else {
						v203 = v109
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v203
					v210 = v100
					return v210
				} else {
					v102 = F_wolfSSL_Malloc(m, v100)
					mBase = m.M
					v105 = m.ExcPending
					if v105 != 0 {
						return int32(0)
					} else {
						if v102 == int32(0) {
							v210 = v7
						} else {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v109 = v102
							v110 = v108
							v111 = int32(0)
							if v109 == v111 {
								v117 = int32(1)
								v119 = v110 + v117
								if base.Ui32(v119) < base.Ui32(int32(128)) {
									v188 = v117
								} else {
									v132 = v117
									v133 = v119
									v134 = v111
									if base.Ui32(int32(16777215)) < base.Ui32(v133) {
										v146 = int32(4)
									} else {
										if base.Ui32(int32(65535)) < base.Ui32(v133) {
											v146 = int32(3)
										} else {
											if base.Ui32(v133) < base.Ui32(int32(256)) {
												v145 = int32(1)
											} else {
												v145 = int32(2)
											}
											v146 = v145
										}
									}
									if v109 == int32(0) {
										v188 = v146 + int32(1)
									} else {
										v150 = v146 | int32(128)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))) = uint8(v150)
										v152 = v146
										v155 = v132
										for {
											v159 = int32(255)
											v165 = int32(base.Ui32(v133) >> (uint(v152&v159<<(uint(int32(3))%32)-int32(8)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v134)), 0, 1))) = uint8(v165)
											v167 = int32(1)
											v168 = v155 + v167
											v170 = v152 - v167
											if v170&v159 != 0 {
												v152 = v170
												v155 = v168
												continue
											} else {
												break
											}
											break
										}
										v176 = v168
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v176+int32(1))), 0, 1))) = uint8(v111)
										v188 = v176
									}
								}
							} else {
								v122 = int32(3)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v122)
								v124 = int32(1)
								v126 = v109 + v124
								v128 = v110 + v124
								if base.Ui32(int32(127)) < base.Ui32(v128) {
									v132 = v124
									v133 = v128
									v134 = v126
									if base.Ui32(int32(16777215)) < base.Ui32(v133) {
										v146 = int32(4)
									} else {
										if base.Ui32(int32(65535)) < base.Ui32(v133) {
											v146 = int32(3)
										} else {
											if base.Ui32(v133) < base.Ui32(int32(256)) {
												v145 = int32(1)
											} else {
												v145 = int32(2)
											}
											v146 = v145
										}
									}
									if v109 == int32(0) {
										v188 = v146 + int32(1)
									} else {
										v150 = v146 | int32(128)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))) = uint8(v150)
										v152 = v146
										v155 = v132
										for {
											v159 = int32(255)
											v165 = int32(base.Ui32(v133) >> (uint(v152&v159<<(uint(int32(3))%32)-int32(8)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v134)), 0, 1))) = uint8(v165)
											v167 = int32(1)
											v168 = v155 + v167
											v170 = v152 - v167
											if v170&v159 != 0 {
												v152 = v170
												v155 = v168
												continue
											} else {
												break
											}
											break
										}
										v176 = v168
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v176+int32(1))), 0, 1))) = uint8(v111)
										v188 = v176
									}
								} else {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))) = uint8(v128)
									v176 = v124
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v176+int32(1))), 0, 1))) = uint8(v111)
									v188 = v176
								}
							}
							v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							if v193 <= int32(0) {
							} else {
								if v193 == int32(0) {
								} else {
									v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									base.MemoryCopy(m, v109+(v188+int32(2)), v199, v193)
								}
							}
							v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							if v201 != 0 {
								v203 = v201 + v100
							} else {
								v203 = v109
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v203
							v210 = v100
						}
						return v210
					}
				}
			} else {
				v210 = v100
				return v210
			}
		}
	}
}
func F_wolfSSL_i2d_RSAPrivateKey(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	if l0 != 0 {
		v4 = F_wolfSSL_RSA_To_Der_ex(m, l0, l1, int32(0))
		v7 = m.ExcPending
		if v7 != 0 {
			return int32(0)
		} else {
			if int32(0) <= v4 {
				v14 = v4
			} else {
				v13 = int32(0)
				v14 = v13
			}
			return v14
		}
	} else {
		v13 = int32(-173)
		v14 = v13
		return v14
	}
}
