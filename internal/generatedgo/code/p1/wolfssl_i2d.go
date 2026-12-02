package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_i2d_ASN1_GENERALSTRING(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	v7 = int32(-1)
	if l0 == int32(0) {
		v169 = v7
		return v169
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
		if v10 == int32(0) {
			v169 = v7
			return v169
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
			if v13 == int32(0) {
				v169 = v7
				return v169
			} else {
				if base.Ui32(v13) < base.Ui32(int32(128)) {
					v73 = int32(1)
				} else {
					if base.Ui32(int32(16777215)) < base.Ui32(v13) {
						v47 = int32(4)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v13) {
							v47 = int32(3)
						} else {
							if base.Ui32(v13) < base.Ui32(int32(256)) {
								v46 = int32(1)
							} else {
								v46 = int32(2)
							}
							v47 = v46
						}
					}
					v73 = v47 + int32(1)
				}
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
				v81 = v73 + int32(1) + v80
				if l1 != 0 {
					v82 = int32(27)
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v83 != 0 {
						v91 = v83
						v92 = v80
						v93 = int32(0)
						if v91 == v93 {
							v97 = int32(1)
							if base.Ui32(v92) < base.Ui32(int32(128)) {
								v148 = v97
							} else {
								v109 = v97
								v110 = v93
								if base.Ui32(int32(16777215)) < base.Ui32(v92) {
									v122 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v92) {
										v122 = int32(3)
									} else {
										if base.Ui32(v92) < base.Ui32(int32(256)) {
											v121 = int32(1)
										} else {
											v121 = int32(2)
										}
										v122 = v121
									}
								}
								if v91 != 0 {
									v124 = v122 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v124)
									v126 = v109
									v129 = v122
									for {
										v132 = int32(255)
										v138 = int32(base.Ui32(v92) >> (uint(v129&v132<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v110)), 0, 1))) = uint8(v138)
										v140 = int32(1)
										v141 = v126 + v140
										v143 = v129 - v140
										if v143&v132 != 0 {
											v126 = v141
											v129 = v143
											continue
										} else {
											break
										}
										break
									}
									v148 = v141
								} else {
									v148 = v122 + int32(1)
								}
							}
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v82)
							v101 = int32(1)
							v103 = v91 + v101
							if base.Ui32(int32(127)) < base.Ui32(v92) {
								v109 = v101
								v110 = v103
								if base.Ui32(int32(16777215)) < base.Ui32(v92) {
									v122 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v92) {
										v122 = int32(3)
									} else {
										if base.Ui32(v92) < base.Ui32(int32(256)) {
											v121 = int32(1)
										} else {
											v121 = int32(2)
										}
										v122 = v121
									}
								}
								if v91 != 0 {
									v124 = v122 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v124)
									v126 = v109
									v129 = v122
									for {
										v132 = int32(255)
										v138 = int32(base.Ui32(v92) >> (uint(v129&v132<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v110)), 0, 1))) = uint8(v138)
										v140 = int32(1)
										v141 = v126 + v140
										v143 = v129 - v140
										if v143&v132 != 0 {
											v126 = v141
											v129 = v143
											continue
										} else {
											break
										}
										break
									}
									v148 = v141
								} else {
									v148 = v122 + int32(1)
								}
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v92)
								v148 = v101
							}
						}
						v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
						if v155 != 0 {
							v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
							base.MemoryCopy(m, v148+int32(1)+v91, v157, v155)
						} else {
						}
						v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						if v159 != 0 {
							v161 = v159 + v81
						} else {
							v161 = v91
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v161
						v169 = v81
						return v169
					} else {
						v84 = F_wolfSSL_Malloc(m, v81)
						mBase = m.M
						v87 = m.ExcPending
						if v87 != 0 {
							return int32(0)
						} else {
							if v84 == int32(0) {
								v169 = v7
							} else {
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
								v91 = v84
								v92 = v90
								v93 = int32(0)
								if v91 == v93 {
									v97 = int32(1)
									if base.Ui32(v92) < base.Ui32(int32(128)) {
										v148 = v97
									} else {
										v109 = v97
										v110 = v93
										if base.Ui32(int32(16777215)) < base.Ui32(v92) {
											v122 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v92) {
												v122 = int32(3)
											} else {
												if base.Ui32(v92) < base.Ui32(int32(256)) {
													v121 = int32(1)
												} else {
													v121 = int32(2)
												}
												v122 = v121
											}
										}
										if v91 != 0 {
											v124 = v122 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v124)
											v126 = v109
											v129 = v122
											for {
												v132 = int32(255)
												v138 = int32(base.Ui32(v92) >> (uint(v129&v132<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v110)), 0, 1))) = uint8(v138)
												v140 = int32(1)
												v141 = v126 + v140
												v143 = v129 - v140
												if v143&v132 != 0 {
													v126 = v141
													v129 = v143
													continue
												} else {
													break
												}
												break
											}
											v148 = v141
										} else {
											v148 = v122 + int32(1)
										}
									}
								} else {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v82)
									v101 = int32(1)
									v103 = v91 + v101
									if base.Ui32(int32(127)) < base.Ui32(v92) {
										v109 = v101
										v110 = v103
										if base.Ui32(int32(16777215)) < base.Ui32(v92) {
											v122 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v92) {
												v122 = int32(3)
											} else {
												if base.Ui32(v92) < base.Ui32(int32(256)) {
													v121 = int32(1)
												} else {
													v121 = int32(2)
												}
												v122 = v121
											}
										}
										if v91 != 0 {
											v124 = v122 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v124)
											v126 = v109
											v129 = v122
											for {
												v132 = int32(255)
												v138 = int32(base.Ui32(v92) >> (uint(v129&v132<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v110)), 0, 1))) = uint8(v138)
												v140 = int32(1)
												v141 = v126 + v140
												v143 = v129 - v140
												if v143&v132 != 0 {
													v126 = v141
													v129 = v143
													continue
												} else {
													break
												}
												break
											}
											v148 = v141
										} else {
											v148 = v122 + int32(1)
										}
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v92)
										v148 = v101
									}
								}
								v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
								if v155 != 0 {
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
									base.MemoryCopy(m, v148+int32(1)+v91, v157, v155)
								} else {
								}
								v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v159 != 0 {
									v161 = v159 + v81
								} else {
									v161 = v91
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v161
								v169 = v81
							}
							return v169
						}
					}
				} else {
					v169 = v81
					return v169
				}
			}
		}
	}
}
func F_wolfSSL_i2d_ASN1_OCTET_STRING(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	v7 = int32(-1)
	if l0 == int32(0) {
		v169 = v7
		return v169
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
		if v10 == int32(0) {
			v169 = v7
			return v169
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
			if v13 == int32(0) {
				v169 = v7
				return v169
			} else {
				if base.Ui32(v13) < base.Ui32(int32(128)) {
					v73 = int32(1)
				} else {
					if base.Ui32(int32(16777215)) < base.Ui32(v13) {
						v47 = int32(4)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v13) {
							v47 = int32(3)
						} else {
							if base.Ui32(v13) < base.Ui32(int32(256)) {
								v46 = int32(1)
							} else {
								v46 = int32(2)
							}
							v47 = v46
						}
					}
					v73 = v47 + int32(1)
				}
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
				v81 = v73 + int32(1) + v80
				if l1 != 0 {
					v82 = int32(4)
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v83 != 0 {
						v91 = v83
						v92 = v80
						v93 = int32(0)
						if v91 == v93 {
							v97 = int32(1)
							if base.Ui32(v92) < base.Ui32(int32(128)) {
								v148 = v97
							} else {
								v109 = v97
								v110 = v93
								if base.Ui32(int32(16777215)) < base.Ui32(v92) {
									v122 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v92) {
										v122 = int32(3)
									} else {
										if base.Ui32(v92) < base.Ui32(int32(256)) {
											v121 = int32(1)
										} else {
											v121 = int32(2)
										}
										v122 = v121
									}
								}
								if v91 != 0 {
									v124 = v122 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v124)
									v126 = v109
									v129 = v122
									for {
										v132 = int32(255)
										v138 = int32(base.Ui32(v92) >> (uint(v129&v132<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v110)), 0, 1))) = uint8(v138)
										v140 = int32(1)
										v141 = v126 + v140
										v143 = v129 - v140
										if v143&v132 != 0 {
											v126 = v141
											v129 = v143
											continue
										} else {
											break
										}
										break
									}
									v148 = v141
								} else {
									v148 = v122 + int32(1)
								}
							}
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v82)
							v101 = int32(1)
							v103 = v91 + v101
							if base.Ui32(int32(127)) < base.Ui32(v92) {
								v109 = v101
								v110 = v103
								if base.Ui32(int32(16777215)) < base.Ui32(v92) {
									v122 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v92) {
										v122 = int32(3)
									} else {
										if base.Ui32(v92) < base.Ui32(int32(256)) {
											v121 = int32(1)
										} else {
											v121 = int32(2)
										}
										v122 = v121
									}
								}
								if v91 != 0 {
									v124 = v122 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v124)
									v126 = v109
									v129 = v122
									for {
										v132 = int32(255)
										v138 = int32(base.Ui32(v92) >> (uint(v129&v132<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v110)), 0, 1))) = uint8(v138)
										v140 = int32(1)
										v141 = v126 + v140
										v143 = v129 - v140
										if v143&v132 != 0 {
											v126 = v141
											v129 = v143
											continue
										} else {
											break
										}
										break
									}
									v148 = v141
								} else {
									v148 = v122 + int32(1)
								}
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v92)
								v148 = v101
							}
						}
						v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
						if v155 != 0 {
							v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
							base.MemoryCopy(m, v148+int32(1)+v91, v157, v155)
						} else {
						}
						v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						if v159 != 0 {
							v161 = v159 + v81
						} else {
							v161 = v91
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v161
						v169 = v81
						return v169
					} else {
						v84 = F_wolfSSL_Malloc(m, v81)
						mBase = m.M
						v87 = m.ExcPending
						if v87 != 0 {
							return int32(0)
						} else {
							if v84 == int32(0) {
								v169 = v7
							} else {
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
								v91 = v84
								v92 = v90
								v93 = int32(0)
								if v91 == v93 {
									v97 = int32(1)
									if base.Ui32(v92) < base.Ui32(int32(128)) {
										v148 = v97
									} else {
										v109 = v97
										v110 = v93
										if base.Ui32(int32(16777215)) < base.Ui32(v92) {
											v122 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v92) {
												v122 = int32(3)
											} else {
												if base.Ui32(v92) < base.Ui32(int32(256)) {
													v121 = int32(1)
												} else {
													v121 = int32(2)
												}
												v122 = v121
											}
										}
										if v91 != 0 {
											v124 = v122 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v124)
											v126 = v109
											v129 = v122
											for {
												v132 = int32(255)
												v138 = int32(base.Ui32(v92) >> (uint(v129&v132<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v110)), 0, 1))) = uint8(v138)
												v140 = int32(1)
												v141 = v126 + v140
												v143 = v129 - v140
												if v143&v132 != 0 {
													v126 = v141
													v129 = v143
													continue
												} else {
													break
												}
												break
											}
											v148 = v141
										} else {
											v148 = v122 + int32(1)
										}
									}
								} else {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v82)
									v101 = int32(1)
									v103 = v91 + v101
									if base.Ui32(int32(127)) < base.Ui32(v92) {
										v109 = v101
										v110 = v103
										if base.Ui32(int32(16777215)) < base.Ui32(v92) {
											v122 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v92) {
												v122 = int32(3)
											} else {
												if base.Ui32(v92) < base.Ui32(int32(256)) {
													v121 = int32(1)
												} else {
													v121 = int32(2)
												}
												v122 = v121
											}
										}
										if v91 != 0 {
											v124 = v122 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v124)
											v126 = v109
											v129 = v122
											for {
												v132 = int32(255)
												v138 = int32(base.Ui32(v92) >> (uint(v129&v132<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v110)), 0, 1))) = uint8(v138)
												v140 = int32(1)
												v141 = v126 + v140
												v143 = v129 - v140
												if v143&v132 != 0 {
													v126 = v141
													v129 = v143
													continue
												} else {
													break
												}
												break
											}
											v148 = v141
										} else {
											v148 = v122 + int32(1)
										}
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v92)
										v148 = v101
									}
								}
								v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
								if v155 != 0 {
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
									base.MemoryCopy(m, v148+int32(1)+v91, v157, v155)
								} else {
								}
								v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v159 != 0 {
									v161 = v159 + v81
								} else {
									v161 = v91
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v161
								v169 = v81
							}
							return v169
						}
					}
				} else {
					v169 = v81
					return v169
				}
			}
		}
	}
}
func F_wolfSSL_i2d_ASN1_SEQUENCE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	v7 = int32(-1)
	if l0 == int32(0) {
		v41 = v7
		return v41
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
		if v10 == int32(0) {
			v41 = v7
			return v41
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
			if v13 == int32(0) {
				v41 = v7
				return v41
			} else {
				if l1 == int32(0) {
					return v13
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v19 == int32(0) {
						v22 = F_wolfSSL_Malloc(m, v13)
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							return int32(0)
						} else {
							if v22 == int32(0) {
								v41 = v7
							} else {
								v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
								v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
								v30 = v29
								v31 = v22
								v32 = v28
								if v30 != 0 {
									base.MemoryCopy(m, v31, v32, v30)
								} else {
								}
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v34 != 0 {
									v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
									v37 = v34 + v35
								} else {
									v37 = v31
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v37
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
								v41 = v39
							}
							return v41
						}
					} else {
						v30 = v13
						v31 = v19
						v32 = v10
						if v30 != 0 {
							base.MemoryCopy(m, v31, v32, v30)
						} else {
						}
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						if v34 != 0 {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
							v37 = v34 + v35
						} else {
							v37 = v31
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v37
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
						v41 = v39
						return v41
					}
				}
			}
		}
	}
}
func F_wolfSSL_i2d_ASN1_TYPE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v273 int32
	_ = v273
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	v7 = int32(-1)
	if l0 == int32(0) {
		v399 = v7
		return v399
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		switch v10 - int32(6) {
		case 0:
			v13 = int32(0)
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v14 == v13 {
				v399 = v13
				return v399
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
				if v17 == int32(0) {
					v399 = v13
					return v399
				} else {
					if l1 == int32(0) {
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
						return v22
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						if v25 != 0 {
							if v24 == int32(0) {
							} else {
								base.MemoryCopy(m, v25, v17, v24)
							}
							v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v404 + v405
							v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
							return v408
						} else {
							v29 = F_wolfSSL_Malloc(m, v24)
							mBase = m.M
							v32 = m.ExcPending
							if v32 != 0 {
								return int32(0)
							} else {
								if v29 == int32(0) {
									v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									if v35 == int32(0) {
										v399 = v13
										return v399
									} else {
										v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
										if v38 == int32(0) {
										} else {
											v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
											base.MemoryCopy(m, v35, v41, v38)
										}
										v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v404 + v405
										v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
										return v408
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v29
									v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
									if v44 != 0 {
										v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
										base.MemoryCopy(m, v29, v45, v44)
									} else {
									}
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
									return v47
								}
							}
						}
					}
				}
			}
		default:
			v399 = v7
			return v399
		case 6:
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v49 == int32(0) {
				v399 = v7
				return v399
			} else {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 76, 4)))
				if v52 == int32(0) {
					v399 = v7
					return v399
				} else {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 64, 4)))
					if v55 == int32(0) {
						v399 = v7
						return v399
					} else {
						if base.Ui32(v55) < base.Ui32(int32(128)) {
							v115 = int32(1)
						} else {
							if base.Ui32(int32(16777215)) < base.Ui32(v55) {
								v89 = int32(4)
							} else {
								if base.Ui32(int32(65535)) < base.Ui32(v55) {
									v89 = int32(3)
								} else {
									if base.Ui32(v55) < base.Ui32(int32(256)) {
										v88 = int32(1)
									} else {
										v88 = int32(2)
									}
									v89 = v88
								}
							}
							v115 = v89 + int32(1)
						}
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 64, 4)))
						v123 = v115 + int32(1) + v122
						if l1 == int32(0) {
							return v123
						} else {
							v127 = int32(12)
							v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							if v128 != 0 {
								v134 = v128
								v135 = v122
								v136 = int32(0)
								if v134 == v136 {
									v140 = int32(1)
									if base.Ui32(v135) < base.Ui32(int32(128)) {
										v191 = v140
									} else {
										v152 = v140
										v153 = v136
										if base.Ui32(int32(16777215)) < base.Ui32(v135) {
											v165 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v135) {
												v165 = int32(3)
											} else {
												if base.Ui32(v135) < base.Ui32(int32(256)) {
													v164 = int32(1)
												} else {
													v164 = int32(2)
												}
												v165 = v164
											}
										}
										if v134 != 0 {
											v167 = v165 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))) = uint8(v167)
											v169 = v152
											v172 = v165
											for {
												v175 = int32(255)
												v181 = int32(base.Ui32(v135) >> (uint(v172&v175<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+v153)), 0, 1))) = uint8(v181)
												v183 = int32(1)
												v184 = v169 + v183
												v186 = v172 - v183
												if v186&v175 != 0 {
													v169 = v184
													v172 = v186
													continue
												} else {
													break
												}
												break
											}
											v191 = v184
										} else {
											v191 = v165 + int32(1)
										}
									}
								} else {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))) = uint8(v127)
									v144 = int32(1)
									v146 = v134 + v144
									if base.Ui32(int32(127)) < base.Ui32(v135) {
										v152 = v144
										v153 = v146
										if base.Ui32(int32(16777215)) < base.Ui32(v135) {
											v165 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v135) {
												v165 = int32(3)
											} else {
												if base.Ui32(v135) < base.Ui32(int32(256)) {
													v164 = int32(1)
												} else {
													v164 = int32(2)
												}
												v165 = v164
											}
										}
										if v134 != 0 {
											v167 = v165 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))) = uint8(v167)
											v169 = v152
											v172 = v165
											for {
												v175 = int32(255)
												v181 = int32(base.Ui32(v135) >> (uint(v172&v175<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+v153)), 0, 1))) = uint8(v181)
												v183 = int32(1)
												v184 = v169 + v183
												v186 = v172 - v183
												if v186&v175 != 0 {
													v169 = v184
													v172 = v186
													continue
												} else {
													break
												}
												break
											}
											v191 = v184
										} else {
											v191 = v165 + int32(1)
										}
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v135)
										v191 = v144
									}
								}
								v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 64, 4)))
								if v198 != 0 {
									v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 76, 4)))
									base.MemoryCopy(m, v134+(v191+int32(1)), v200, v198)
								} else {
								}
								v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v202 != 0 {
									v204 = v202 + v123
								} else {
									v204 = v134
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v204
								return v123
							} else {
								v129 = F_wolfSSL_Malloc(m, v123)
								mBase = m.M
								v130 = m.ExcPending
								if v130 != 0 {
									return int32(0)
								} else {
									if v129 == int32(0) {
										v399 = v7
										return v399
									} else {
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 64, 4)))
										v134 = v129
										v135 = v133
										v136 = int32(0)
										if v134 == v136 {
											v140 = int32(1)
											if base.Ui32(v135) < base.Ui32(int32(128)) {
												v191 = v140
											} else {
												v152 = v140
												v153 = v136
												if base.Ui32(int32(16777215)) < base.Ui32(v135) {
													v165 = int32(4)
												} else {
													if base.Ui32(int32(65535)) < base.Ui32(v135) {
														v165 = int32(3)
													} else {
														if base.Ui32(v135) < base.Ui32(int32(256)) {
															v164 = int32(1)
														} else {
															v164 = int32(2)
														}
														v165 = v164
													}
												}
												if v134 != 0 {
													v167 = v165 | int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))) = uint8(v167)
													v169 = v152
													v172 = v165
													for {
														v175 = int32(255)
														v181 = int32(base.Ui32(v135) >> (uint(v172&v175<<(uint(int32(3))%32)-int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+v153)), 0, 1))) = uint8(v181)
														v183 = int32(1)
														v184 = v169 + v183
														v186 = v172 - v183
														if v186&v175 != 0 {
															v169 = v184
															v172 = v186
															continue
														} else {
															break
														}
														break
													}
													v191 = v184
												} else {
													v191 = v165 + int32(1)
												}
											}
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))) = uint8(v127)
											v144 = int32(1)
											v146 = v134 + v144
											if base.Ui32(int32(127)) < base.Ui32(v135) {
												v152 = v144
												v153 = v146
												if base.Ui32(int32(16777215)) < base.Ui32(v135) {
													v165 = int32(4)
												} else {
													if base.Ui32(int32(65535)) < base.Ui32(v135) {
														v165 = int32(3)
													} else {
														if base.Ui32(v135) < base.Ui32(int32(256)) {
															v164 = int32(1)
														} else {
															v164 = int32(2)
														}
														v165 = v164
													}
												}
												if v134 != 0 {
													v167 = v165 | int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))) = uint8(v167)
													v169 = v152
													v172 = v165
													for {
														v175 = int32(255)
														v181 = int32(base.Ui32(v135) >> (uint(v172&v175<<(uint(int32(3))%32)-int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+v153)), 0, 1))) = uint8(v181)
														v183 = int32(1)
														v184 = v169 + v183
														v186 = v172 - v183
														if v186&v175 != 0 {
															v169 = v184
															v172 = v186
															continue
														} else {
															break
														}
														break
													}
													v191 = v184
												} else {
													v191 = v165 + int32(1)
												}
											} else {
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v135)
												v191 = v144
											}
										}
										v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 64, 4)))
										if v198 != 0 {
											v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 76, 4)))
											base.MemoryCopy(m, v134+(v191+int32(1)), v200, v198)
										} else {
										}
										v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if v202 != 0 {
											v204 = v202 + v123
										} else {
											v204 = v134
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v204
										return v123
									}
								}
							}
						}
					}
				}
			}
		case 10:
			v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v365 == int32(0) {
				v399 = v7
				return v399
			} else {
				v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 76, 4)))
				if v368 == int32(0) {
					v399 = v7
					return v399
				} else {
					v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 64, 4)))
					if v371 == int32(0) {
						v399 = v7
						return v399
					} else {
						if l1 == int32(0) {
							return v371
						} else {
							v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							if v377 == int32(0) {
								v380 = F_wolfSSL_Malloc(m, v371)
								mBase = m.M
								v381 = m.ExcPending
								if v381 != 0 {
									return int32(0)
								} else {
									if v380 == int32(0) {
										v399 = v7
									} else {
										v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 76, 4)))
										v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 64, 4)))
										v386 = v385
										v387 = v384
										v388 = v380
										if v386 != 0 {
											base.MemoryCopy(m, v388, v387, v386)
										} else {
										}
										v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if v390 != 0 {
											v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 64, 4)))
											v393 = v390 + v391
										} else {
											v393 = v388
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v393
										v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 64, 4)))
										v399 = v395
									}
									return v399
								}
							} else {
								v386 = v371
								v387 = v368
								v388 = v377
								if v386 != 0 {
									base.MemoryCopy(m, v388, v387, v386)
								} else {
								}
								v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v390 != 0 {
									v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 64, 4)))
									v393 = v390 + v391
								} else {
									v393 = v388
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v393
								v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 64, 4)))
								v399 = v395
								return v399
							}
						}
					}
				}
			}
		case 18:
			v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v207 == int32(0) {
				v399 = v7
				return v399
			} else {
				v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 76, 4)))
				if v210 == int32(0) {
					v399 = v7
					return v399
				} else {
					v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 64, 4)))
					if v213 == int32(0) {
						v399 = v7
						return v399
					} else {
						if base.Ui32(v213) < base.Ui32(int32(128)) {
							v273 = int32(1)
						} else {
							if base.Ui32(int32(16777215)) < base.Ui32(v213) {
								v247 = int32(4)
							} else {
								if base.Ui32(int32(65535)) < base.Ui32(v213) {
									v247 = int32(3)
								} else {
									if base.Ui32(v213) < base.Ui32(int32(256)) {
										v246 = int32(1)
									} else {
										v246 = int32(2)
									}
									v247 = v246
								}
							}
							v273 = v247 + int32(1)
						}
						v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 64, 4)))
						v281 = v273 + int32(1) + v280
						if l1 == int32(0) {
							return v281
						} else {
							v285 = int32(27)
							v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							if v286 != 0 {
								v292 = v286
								v293 = v280
								v294 = int32(0)
								if v292 == v294 {
									v298 = int32(1)
									if base.Ui32(v293) < base.Ui32(int32(128)) {
										v349 = v298
									} else {
										v310 = v298
										v311 = v294
										if base.Ui32(int32(16777215)) < base.Ui32(v293) {
											v323 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v293) {
												v323 = int32(3)
											} else {
												if base.Ui32(v293) < base.Ui32(int32(256)) {
													v322 = int32(1)
												} else {
													v322 = int32(2)
												}
												v323 = v322
											}
										}
										if v292 != 0 {
											v325 = v323 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 1))) = uint8(v325)
											v327 = v310
											v330 = v323
											for {
												v333 = int32(255)
												v339 = int32(base.Ui32(v293) >> (uint(v330&v333<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327+v311)), 0, 1))) = uint8(v339)
												v341 = int32(1)
												v342 = v327 + v341
												v344 = v330 - v341
												if v344&v333 != 0 {
													v327 = v342
													v330 = v344
													continue
												} else {
													break
												}
												break
											}
											v349 = v342
										} else {
											v349 = v323 + int32(1)
										}
									}
								} else {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))) = uint8(v285)
									v302 = int32(1)
									v304 = v292 + v302
									if base.Ui32(int32(127)) < base.Ui32(v293) {
										v310 = v302
										v311 = v304
										if base.Ui32(int32(16777215)) < base.Ui32(v293) {
											v323 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v293) {
												v323 = int32(3)
											} else {
												if base.Ui32(v293) < base.Ui32(int32(256)) {
													v322 = int32(1)
												} else {
													v322 = int32(2)
												}
												v323 = v322
											}
										}
										if v292 != 0 {
											v325 = v323 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 1))) = uint8(v325)
											v327 = v310
											v330 = v323
											for {
												v333 = int32(255)
												v339 = int32(base.Ui32(v293) >> (uint(v330&v333<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327+v311)), 0, 1))) = uint8(v339)
												v341 = int32(1)
												v342 = v327 + v341
												v344 = v330 - v341
												if v344&v333 != 0 {
													v327 = v342
													v330 = v344
													continue
												} else {
													break
												}
												break
											}
											v349 = v342
										} else {
											v349 = v323 + int32(1)
										}
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 1))) = uint8(v293)
										v349 = v302
									}
								}
								v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 64, 4)))
								if v356 != 0 {
									v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 76, 4)))
									base.MemoryCopy(m, v292+(v349+int32(1)), v358, v356)
								} else {
								}
								v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v360 != 0 {
									v362 = v360 + v281
								} else {
									v362 = v292
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v362
								return v281
							} else {
								v287 = F_wolfSSL_Malloc(m, v281)
								mBase = m.M
								v288 = m.ExcPending
								if v288 != 0 {
									return int32(0)
								} else {
									if v287 == int32(0) {
										v399 = v7
										return v399
									} else {
										v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 64, 4)))
										v292 = v287
										v293 = v291
										v294 = int32(0)
										if v292 == v294 {
											v298 = int32(1)
											if base.Ui32(v293) < base.Ui32(int32(128)) {
												v349 = v298
											} else {
												v310 = v298
												v311 = v294
												if base.Ui32(int32(16777215)) < base.Ui32(v293) {
													v323 = int32(4)
												} else {
													if base.Ui32(int32(65535)) < base.Ui32(v293) {
														v323 = int32(3)
													} else {
														if base.Ui32(v293) < base.Ui32(int32(256)) {
															v322 = int32(1)
														} else {
															v322 = int32(2)
														}
														v323 = v322
													}
												}
												if v292 != 0 {
													v325 = v323 | int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 1))) = uint8(v325)
													v327 = v310
													v330 = v323
													for {
														v333 = int32(255)
														v339 = int32(base.Ui32(v293) >> (uint(v330&v333<<(uint(int32(3))%32)-int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327+v311)), 0, 1))) = uint8(v339)
														v341 = int32(1)
														v342 = v327 + v341
														v344 = v330 - v341
														if v344&v333 != 0 {
															v327 = v342
															v330 = v344
															continue
														} else {
															break
														}
														break
													}
													v349 = v342
												} else {
													v349 = v323 + int32(1)
												}
											}
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))) = uint8(v285)
											v302 = int32(1)
											v304 = v292 + v302
											if base.Ui32(int32(127)) < base.Ui32(v293) {
												v310 = v302
												v311 = v304
												if base.Ui32(int32(16777215)) < base.Ui32(v293) {
													v323 = int32(4)
												} else {
													if base.Ui32(int32(65535)) < base.Ui32(v293) {
														v323 = int32(3)
													} else {
														if base.Ui32(v293) < base.Ui32(int32(256)) {
															v322 = int32(1)
														} else {
															v322 = int32(2)
														}
														v323 = v322
													}
												}
												if v292 != 0 {
													v325 = v323 | int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 1))) = uint8(v325)
													v327 = v310
													v330 = v323
													for {
														v333 = int32(255)
														v339 = int32(base.Ui32(v293) >> (uint(v330&v333<<(uint(int32(3))%32)-int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327+v311)), 0, 1))) = uint8(v339)
														v341 = int32(1)
														v342 = v327 + v341
														v344 = v330 - v341
														if v344&v333 != 0 {
															v327 = v342
															v330 = v344
															continue
														} else {
															break
														}
														break
													}
													v349 = v342
												} else {
													v349 = v323 + int32(1)
												}
											} else {
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 1))) = uint8(v293)
												v349 = v302
											}
										}
										v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 64, 4)))
										if v356 != 0 {
											v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 76, 4)))
											base.MemoryCopy(m, v292+(v349+int32(1)), v358, v356)
										} else {
										}
										v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if v360 != 0 {
											v362 = v360 + v281
										} else {
											v362 = v292
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v362
										return v281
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
func F_wolfSSL_i2d_SSL_SESSION(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145, v145__h uint64
	_, _ = v145, v145__h
	var v149, v149__h uint64
	_, _ = v149, v149__h
	var v153, v153__h uint64
	_, _ = v153, v153__h
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v171, v171__h uint64
	_, _ = v171, v171__h
	var v175, v175__h uint64
	_, _ = v175, v175__h
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 + int32(-64)
	m.G0 = v13
	if l0 == v3 {
		v77 = v3
	} else {
		if base.Ui32(l0) < base.Ui32(int32(18978080)) {
			v77 = l0
		} else {
			if base.Ui32(int32(18995680)) <= base.Ui32(l0) {
				v77 = l0
			} else {
				v22 = F_wc_LockMutex(m, int32(18978048))
				mBase = m.M
				if v22 != 0 {
					v77 = v3
				} else {
					v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
					if base.Ui32(int32(10)) < base.Ui32(v23) {
						v71 = v3
					} else {
						v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
						if base.Ui32(int32(2)) < base.Ui32(v26) {
							v71 = v3
						} else {
							v29 = base.AtomicFence(m)
							v31 = F_wc_LockMutex(m, int32(18970800))
							mBase = m.M
							if v31 != 0 {
								v71 = v3
							} else {
								v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
								v33 = base.AtomicFence(m)
								v40 = v23*int32(656) + int32(18970832) + v32*int32(216)
								v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 108, 1))))
								if v41 == int32(0) {
									v66 = v3
								} else {
									v49 = F_wc_Md5Hash(m, v40+int32(76), int32(32), v13)
									mBase = m.M
									if v49 != 0 {
										v66 = v3
									} else {
										v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
										v58 = int32(8)
										if v51 == int32(base.Ui32((v52^base.I32_rotr(v52, int32(16)))&int32(-16711936))>>(uint(v58)%32))^base.I32_rotr(v52, v58) {
											v64 = v40 + int32(8)
										} else {
											v64 = int32(0)
										}
										v66 = v64
									}
								}
								v69 = F_wc_UnLockMutex(m, int32(18970800))
								mBase = m.M
								v71 = v66
							}
						}
					}
					v75 = F_wc_UnLockMutex(m, int32(18978048))
					mBase = m.M
					v77 = v71
				}
			}
		}
	}
	m.G0 = v13 - int32(-64)
	if v77 == int32(0) {
		return int32(-173)
	} else {
		v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 178, 1))))
		v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 100, 1))))
		v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 156, 2))))
		v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 44, 1))))
		v99 = v87 + (v88 + v89) + v92<<(uint(int32(5))%32)&int32(32) + int32(70)
		if l1 != 0 {
			v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v100 != 0 {
				v108 = v100
				v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 56, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))) = uint8(v109)
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 60, 4)))
				v112 = int32(16)
				v115 = int32(-16711936)
				v117 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 1, 4))) = int32(base.Ui32((v111^base.I32_rotr(v111, v112))&v115)>>(uint(v117)%32)) ^ base.I32_rotr(v111, v117)
				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 64, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 5, 4))) = int32(base.Ui32((v123^base.I32_rotr(v123, v112))&v115)>>(uint(v117)%32)) ^ base.I32_rotr(v123, v117)
				v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 100, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 9, 1))) = uint8(v135)
				if v135 != 0 {
					base.MemoryCopy(m, v108+int32(10), v77+int32(68), v135)
				} else {
				}
				v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 100, 1))))
				v143 = v108 + v142
				v145, v145__h, v149, v149__h, v153, v153__h = base.Simd_p_fx224(m, v77, v143)
				v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 150, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 58, 1))) = uint8(v156)
				v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 44, 1))))
				v162 = v158 << (uint(int32(5)) % 32) & int32(32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 59, 1))) = uint8(v162)
				v165 = v142 + int32(60)
				v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 44, 1))))
				if v166&int32(1) != 0 {
					v169 = v108 + v165
					v171, v171__h, v175, v175__h = base.Simd_p_fx225(m, v77, v169)
					v181 = v142 + int32(92)
				} else {
					v181 = v165
				}
				v182 = v108 + v181
				v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 152, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))) = uint8(v183)
				v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 153, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1, 1))) = uint8(v185)
				v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 154, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 2, 1))) = uint8(v187)
				v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 155, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 3, 1))) = uint8(v189)
				v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 156, 2))))
				v192 = int32(8)
				v196 = v191<<(uint(v192)%32) | int32(base.Ui32(v191)>>(uint(v192)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 2))) = uint16(v196)
				v199 = v181 + int32(6)
				v200 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 156, 2))))
				if v200 != 0 {
					base.MemoryCopy(m, v199+v108, v77+int32(158), v200)
				} else {
				}
				v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 156, 2))))
				v207 = v108 + (v199 + v205)
				v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 178, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))) = uint8(v208)
				v211 = v207 + int32(1)
				if v208 != 0 {
					base.MemoryCopy(m, v211, v77+int32(179), v208)
				} else {
				}
				v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 178, 1))))
				v216 = v211 + v215
				v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 211, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))) = uint8(v217)
				v219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 212, 2))))
				v220 = int32(8)
				v224 = v219<<(uint(v220)%32) | int32(base.Ui32(v219)>>(uint(v220)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 1, 2))) = uint16(v224)
				return v99
			} else {
				v101 = F_wolfSSL_Malloc(m, v99)
				mBase = m.M
				v104 = m.ExcPending
				if v104 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v101
					if v101 != 0 {
						v108 = v101
						v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 56, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))) = uint8(v109)
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 60, 4)))
						v112 = int32(16)
						v115 = int32(-16711936)
						v117 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 1, 4))) = int32(base.Ui32((v111^base.I32_rotr(v111, v112))&v115)>>(uint(v117)%32)) ^ base.I32_rotr(v111, v117)
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 64, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 5, 4))) = int32(base.Ui32((v123^base.I32_rotr(v123, v112))&v115)>>(uint(v117)%32)) ^ base.I32_rotr(v123, v117)
						v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 100, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 9, 1))) = uint8(v135)
						if v135 != 0 {
							base.MemoryCopy(m, v108+int32(10), v77+int32(68), v135)
						} else {
						}
						v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 100, 1))))
						v143 = v108 + v142
						v145, v145__h, v149, v149__h, v153, v153__h = base.Simd_p_fx224(m, v77, v143)
						v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 150, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 58, 1))) = uint8(v156)
						v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 44, 1))))
						v162 = v158 << (uint(int32(5)) % 32) & int32(32)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 59, 1))) = uint8(v162)
						v165 = v142 + int32(60)
						v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 44, 1))))
						if v166&int32(1) != 0 {
							v169 = v108 + v165
							v171, v171__h, v175, v175__h = base.Simd_p_fx225(m, v77, v169)
							v181 = v142 + int32(92)
						} else {
							v181 = v165
						}
						v182 = v108 + v181
						v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 152, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))) = uint8(v183)
						v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 153, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1, 1))) = uint8(v185)
						v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 154, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 2, 1))) = uint8(v187)
						v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 155, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 3, 1))) = uint8(v189)
						v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 156, 2))))
						v192 = int32(8)
						v196 = v191<<(uint(v192)%32) | int32(base.Ui32(v191)>>(uint(v192)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 2))) = uint16(v196)
						v199 = v181 + int32(6)
						v200 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 156, 2))))
						if v200 != 0 {
							base.MemoryCopy(m, v199+v108, v77+int32(158), v200)
						} else {
						}
						v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 156, 2))))
						v207 = v108 + (v199 + v205)
						v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 178, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))) = uint8(v208)
						v211 = v207 + int32(1)
						if v208 != 0 {
							base.MemoryCopy(m, v211, v77+int32(179), v208)
						} else {
						}
						v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 178, 1))))
						v216 = v211 + v215
						v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 211, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))) = uint8(v217)
						v219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 212, 2))))
						v220 = int32(8)
						v224 = v219<<(uint(v220)%32) | int32(base.Ui32(v219)>>(uint(v220)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 1, 2))) = uint16(v224)
						return v99
					} else {
						return int32(0)
					}
				}
			}
		} else {
			return v99
		}
	}
}
func F_wolfSSL_i2d_X509_CRL(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v3
	if l0 == v3 {
		v63 = int32(-173)
		m.G0 = v9 + int32(16)
		return v63
	} else {
		v20 = F_BufferStoreCRL(m, l0, int32(0), v9+int32(12), int32(2))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			if v20 != int32(1) {
				v63 = v3
				m.G0 = v9 + int32(16)
				return v63
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				if v26 <= int32(0) {
					v63 = v3
					m.G0 = v9 + int32(16)
					return v63
				} else {
					if l1 == int32(0) {
						v63 = v26
						m.G0 = v9 + int32(16)
						return v63
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						if v31 == int32(0) {
							v34 = F_wolfSSL_Malloc(m, v26)
							mBase = m.M
							v35 = m.ExcPending
							if v35 != 0 {
								return int32(0)
							} else {
								if v34 == int32(0) {
									v63 = int32(-125)
									m.G0 = v9 + int32(16)
									return v63
								} else {
									v42 = F_BufferStoreCRL(m, l0, v34, v9+int32(12), int32(2))
									mBase = m.M
									v43 = m.ExcPending
									if v43 != 0 {
										return int32(0)
									} else {
										if v42 == int32(1) {
											v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
											v59 = v34
											v60 = v46
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v59
											v63 = v60
											m.G0 = v9 + int32(16)
											return v63
										} else {
											F_wolfSSL_Free(m, v34)
											mBase = m.M
											v48 = m.ExcPending
											if v48 != 0 {
												return int32(0)
											} else {
												v63 = v3
												m.G0 = v9 + int32(16)
												return v63
											}
										}
									}
								}
							}
						} else {
							v52 = F_BufferStoreCRL(m, l0, v31, v9+int32(12), int32(2))
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								if v52 != int32(1) {
									v63 = v3
								} else {
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v59 = v56 + v57
									v60 = v56
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v59
									v63 = v60
								}
								m.G0 = v9 + int32(16)
								return v63
							}
						}
					}
				}
			}
		}
	}
}
