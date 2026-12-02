package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_EC_GROUP_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	v4 = int32(-1)
	if l0 == int32(0) {
		v16 = v4
	} else {
		if l1 == int32(0) {
			v16 = v4
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if v10 != v11 {
				v16 = int32(1)
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v16 = base.B2i32(v13 != v14)
			}
		}
	}
	return v16
}
func F_wolfSSL_EC_KEY_get0_private_key(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	v2 = int32(0)
	if l0 == v2 {
		v17 = v2
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v6 == int32(0) {
			v17 = v6
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
			if v9 == int32(0) {
				v17 = v6
			} else {
				v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
				if v12 == int32(0) {
					v17 = v2
				} else {
					v17 = v6
				}
			}
		}
	}
	return v17
}
func F_wolfSSL_EC_KEY_new_ex(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v110 int32
	_ = v110
	v6 = F_wolfSSL_Malloc(m, int32(32))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 == int32(0) {
			F_wolfSSL_EC_KEY_free(m, v6)
			mBase = m.M
			v110 = m.ExcPending
			if v110 != 0 {
				return int32(0)
			} else {
				return int32(0)
			}
		} else {
			v12, v12__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v6, int32(16), v12, v12__h)
			base.Simd_p_v128_store(m, v6, int32(0), v12, v12__h)
			v18 = int32(4)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 1))) = uint8(v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(28))), 0, 4))) = int32(1)
			v26 = F_wolfSSL_Malloc(m, int32(8272))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v26
				if v26 == int32(0) {
					F_wolfSSL_EC_KEY_free(m, v6)
					mBase = m.M
					v110 = m.ExcPending
					if v110 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					if v26 == int32(0) {
						v51 = int32(-173)
					} else {
						v34 = int32(0)
						base.MemoryFill(m, v26, v34, int32(8272))
						v47 = F_sp_init_multi(m, v26+int32(6208), v26+int32(24), v26+int32(2084), v26+int32(4144), v34, v34)
						mBase = m.M
						if v47 != 0 {
							v51 = int32(-125)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4))) = l0
							v51 = int32(0)
						}
					}
					if v51 != 0 {
						F_wolfSSL_EC_KEY_free(m, v6)
						mBase = m.M
						v110 = m.ExcPending
						if v110 != 0 {
							return int32(0)
						} else {
							return int32(0)
						}
					} else {
						v53 = F_wolfSSL_Malloc(m, int32(12))
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							if v53 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(0)
								F_wolfSSL_EC_KEY_free(m, v6)
								mBase = m.M
								v110 = m.ExcPending
								if v110 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(-1)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v53
								v65 = F_wolfSSL_Malloc(m, int32(20))
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return int32(0)
								} else {
									if v65 != 0 {
										v67 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4))) = v67
										v69, v69__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v65, v67, v69, v69__h)
										v72 = F_wc_ecc_new_point(m)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4))) = v72
											if v72 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v65
												v82 = F_wolfSSL_Malloc(m, int32(2068))
												mBase = m.M
												v83 = m.ExcPending
												if v83 != 0 {
													return int32(0)
												} else {
													if v82 != 0 {
														v84 = int32(0)
														base.MemoryFill(m, v82, v84, int32(2068))
														v88 = v82 + int32(8)
														if v88 == v84 {
														} else {
															v92 = int32(0)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 2))) = uint16(v92)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4))) = v92
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 1))) = uint8(v92)
															v98 = int32(513)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 2, 2))) = uint16(v98)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4))) = v88
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v82
														return v6
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(0)
														F_wolfSSL_EC_KEY_free(m, v6)
														mBase = m.M
														v110 = m.ExcPending
														if v110 != 0 {
															return int32(0)
														} else {
															return int32(0)
														}
													}
												}
											} else {
												F_wolfSSL_Free(m, v65)
												mBase = m.M
												v76 = m.ExcPending
												if v76 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(0)
													F_wolfSSL_EC_KEY_free(m, v6)
													mBase = m.M
													v110 = m.ExcPending
													if v110 != 0 {
														return int32(0)
													} else {
														return int32(0)
													}
												}
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(0)
										F_wolfSSL_EC_KEY_free(m, v6)
										mBase = m.M
										v110 = m.ExcPending
										if v110 != 0 {
											return int32(0)
										} else {
											return int32(0)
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
func F_wolfSSL_EC_POINT_is_at_infinity(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	v3 = int32(0)
	if l0 == v3 {
		v167 = v3
		return v167
	} else {
		if l1 == int32(0) {
			v167 = v3
			return v167
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if v8 == int32(0) {
				v167 = v3
				return v167
			} else {
				v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
				if v11 != 0 {
					v152 = v8
					if v152 == int32(0) {
						v160 = int32(-173)
					} else {
						v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 2))))
						if v156 != 0 {
							v160 = int32(0)
						} else {
							v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 2060, 2))))
							if v157 != 0 {
								v160 = int32(0)
							} else {
								v160 = int32(1)
							}
						}
					}
					v161 = int32(0)
					if v161 < v160 {
						v164 = v160
					} else {
						v164 = v161
					}
					v167 = v164
					return v167
				} else {
					v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v12 != 0 {
						v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
						if v13 == int32(0) {
							v170 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v170)
							return v170
						} else {
							v16 = int32(0)
							v25 = base.B2i32(v13 == v16) | base.B2i32(v8 == v16)
							if v25 != 0 {
								v26 = int32(-98)
							} else {
								v26 = v16
							}
							v28 = base.B2i32(v13 == v8)
							if v13 == v8 {
								v29 = v26
							} else {
								v29 = int32(-98)
							}
							if v13 == v8 {
								v53 = v29
							} else {
								if v25 != 0 {
									v53 = v29
								} else {
									v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
									v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))))
									if base.Ui32(v32) < base.Ui32(v31) {
										v53 = int32(-98)
									} else {
										if v31 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(0)
										} else {
											v39 = v31 << (uint(int32(2)) % 32)
											if v39 == int32(0) {
											} else {
												v42 = int32(8)
												base.MemoryCopy(m, v8+v42, v13+v42, v39)
											}
										}
										v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v48)
										v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))) = uint8(v50)
										v53 = int32(0)
									}
								}
							}
							if v53 != 0 {
								v170 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v170)
								return v170
							} else {
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								if v56 != 0 {
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
									if v57 == int32(0) {
										v170 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v170)
										return v170
									} else {
										v61 = v8 + int32(2060)
										v62 = int32(0)
										v71 = base.B2i32(v57 == v62) | base.B2i32(v61 == v62)
										if v71 != 0 {
											v72 = int32(-98)
										} else {
											v72 = v62
										}
										v74 = base.B2i32(v57 == v61)
										if v57 == v61 {
											v75 = v72
										} else {
											v75 = int32(-98)
										}
										if v57 == v61 {
											v99 = v75
										} else {
											if v71 != 0 {
												v99 = v75
											} else {
												v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))))
												v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 2, 2))))
												if base.Ui32(v78) < base.Ui32(v77) {
													v99 = int32(-98)
												} else {
													if v77 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4))) = int32(0)
													} else {
														v85 = v77 << (uint(int32(2)) % 32)
														if v85 == int32(0) {
														} else {
															base.MemoryCopy(m, v8+int32(2068), v57+int32(8), v85)
														}
													}
													v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))) = uint16(v94)
													v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 1))) = uint8(v96)
													v99 = int32(0)
												}
											}
										}
										if v99 != 0 {
											v170 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v170)
											return v170
										} else {
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											if v102 != 0 {
												v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
												if v103 == int32(0) {
													v170 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v170)
													return v170
												} else {
													v107 = v8 + int32(4120)
													v108 = int32(0)
													v117 = base.B2i32(v103 == v108) | base.B2i32(v107 == v108)
													if v117 != 0 {
														v118 = int32(-98)
													} else {
														v118 = v108
													}
													v120 = base.B2i32(v103 == v107)
													if v103 == v107 {
														v121 = v118
													} else {
														v121 = int32(-98)
													}
													if v103 == v107 {
														v145 = v121
													} else {
														if v117 != 0 {
															v145 = v121
														} else {
															v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
															v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 2, 2))))
															if base.Ui32(v124) < base.Ui32(v123) {
																v145 = int32(-98)
															} else {
																if v123 == int32(0) {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4))) = int32(0)
																} else {
																	v131 = v123 << (uint(int32(2)) % 32)
																	if v131 == int32(0) {
																	} else {
																		base.MemoryCopy(m, v8+int32(4128), v103+int32(8), v131)
																	}
																}
																v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 2))) = uint16(v140)
																v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 1))) = uint8(v142)
																v145 = int32(0)
															}
														}
													}
													if v145 != 0 {
														v170 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v170)
														return v170
													} else {
														v148 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v148)
														v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
														v152 = v150
														if v152 == int32(0) {
															v160 = int32(-173)
														} else {
															v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 2))))
															if v156 != 0 {
																v160 = int32(0)
															} else {
																v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 2060, 2))))
																if v157 != 0 {
																	v160 = int32(0)
																} else {
																	v160 = int32(1)
																}
															}
														}
														v161 = int32(0)
														if v161 < v160 {
															v164 = v160
														} else {
															v164 = v161
														}
														v167 = v164
														return v167
													}
												}
											} else {
												v148 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v148)
												v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
												v152 = v150
												if v152 == int32(0) {
													v160 = int32(-173)
												} else {
													v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 2))))
													if v156 != 0 {
														v160 = int32(0)
													} else {
														v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 2060, 2))))
														if v157 != 0 {
															v160 = int32(0)
														} else {
															v160 = int32(1)
														}
													}
												}
												v161 = int32(0)
												if v161 < v160 {
													v164 = v160
												} else {
													v164 = v161
												}
												v167 = v164
												return v167
											}
										}
									}
								} else {
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									if v102 != 0 {
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
										if v103 == int32(0) {
											v170 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v170)
											return v170
										} else {
											v107 = v8 + int32(4120)
											v108 = int32(0)
											v117 = base.B2i32(v103 == v108) | base.B2i32(v107 == v108)
											if v117 != 0 {
												v118 = int32(-98)
											} else {
												v118 = v108
											}
											v120 = base.B2i32(v103 == v107)
											if v103 == v107 {
												v121 = v118
											} else {
												v121 = int32(-98)
											}
											if v103 == v107 {
												v145 = v121
											} else {
												if v117 != 0 {
													v145 = v121
												} else {
													v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
													v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 2, 2))))
													if base.Ui32(v124) < base.Ui32(v123) {
														v145 = int32(-98)
													} else {
														if v123 == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4))) = int32(0)
														} else {
															v131 = v123 << (uint(int32(2)) % 32)
															if v131 == int32(0) {
															} else {
																base.MemoryCopy(m, v8+int32(4128), v103+int32(8), v131)
															}
														}
														v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 2))) = uint16(v140)
														v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 1))) = uint8(v142)
														v145 = int32(0)
													}
												}
											}
											if v145 != 0 {
												v170 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v170)
												return v170
											} else {
												v148 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v148)
												v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
												v152 = v150
												if v152 == int32(0) {
													v160 = int32(-173)
												} else {
													v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 2))))
													if v156 != 0 {
														v160 = int32(0)
													} else {
														v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 2060, 2))))
														if v157 != 0 {
															v160 = int32(0)
														} else {
															v160 = int32(1)
														}
													}
												}
												v161 = int32(0)
												if v161 < v160 {
													v164 = v160
												} else {
													v164 = v161
												}
												v167 = v164
												return v167
											}
										}
									} else {
										v148 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v148)
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
										v152 = v150
										if v152 == int32(0) {
											v160 = int32(-173)
										} else {
											v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 2))))
											if v156 != 0 {
												v160 = int32(0)
											} else {
												v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 2060, 2))))
												if v157 != 0 {
													v160 = int32(0)
												} else {
													v160 = int32(1)
												}
											}
										}
										v161 = int32(0)
										if v161 < v160 {
											v164 = v160
										} else {
											v164 = v161
										}
										v167 = v164
										return v167
									}
								}
							}
						}
					} else {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						if v56 != 0 {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
							if v57 == int32(0) {
								v170 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v170)
								return v170
							} else {
								v61 = v8 + int32(2060)
								v62 = int32(0)
								v71 = base.B2i32(v57 == v62) | base.B2i32(v61 == v62)
								if v71 != 0 {
									v72 = int32(-98)
								} else {
									v72 = v62
								}
								v74 = base.B2i32(v57 == v61)
								if v57 == v61 {
									v75 = v72
								} else {
									v75 = int32(-98)
								}
								if v57 == v61 {
									v99 = v75
								} else {
									if v71 != 0 {
										v99 = v75
									} else {
										v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))))
										v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 2, 2))))
										if base.Ui32(v78) < base.Ui32(v77) {
											v99 = int32(-98)
										} else {
											if v77 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4))) = int32(0)
											} else {
												v85 = v77 << (uint(int32(2)) % 32)
												if v85 == int32(0) {
												} else {
													base.MemoryCopy(m, v8+int32(2068), v57+int32(8), v85)
												}
											}
											v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))) = uint16(v94)
											v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 1))) = uint8(v96)
											v99 = int32(0)
										}
									}
								}
								if v99 != 0 {
									v170 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v170)
									return v170
								} else {
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									if v102 != 0 {
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
										if v103 == int32(0) {
											v170 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v170)
											return v170
										} else {
											v107 = v8 + int32(4120)
											v108 = int32(0)
											v117 = base.B2i32(v103 == v108) | base.B2i32(v107 == v108)
											if v117 != 0 {
												v118 = int32(-98)
											} else {
												v118 = v108
											}
											v120 = base.B2i32(v103 == v107)
											if v103 == v107 {
												v121 = v118
											} else {
												v121 = int32(-98)
											}
											if v103 == v107 {
												v145 = v121
											} else {
												if v117 != 0 {
													v145 = v121
												} else {
													v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
													v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 2, 2))))
													if base.Ui32(v124) < base.Ui32(v123) {
														v145 = int32(-98)
													} else {
														if v123 == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4))) = int32(0)
														} else {
															v131 = v123 << (uint(int32(2)) % 32)
															if v131 == int32(0) {
															} else {
																base.MemoryCopy(m, v8+int32(4128), v103+int32(8), v131)
															}
														}
														v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 2))) = uint16(v140)
														v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 1))) = uint8(v142)
														v145 = int32(0)
													}
												}
											}
											if v145 != 0 {
												v170 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v170)
												return v170
											} else {
												v148 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v148)
												v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
												v152 = v150
												if v152 == int32(0) {
													v160 = int32(-173)
												} else {
													v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 2))))
													if v156 != 0 {
														v160 = int32(0)
													} else {
														v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 2060, 2))))
														if v157 != 0 {
															v160 = int32(0)
														} else {
															v160 = int32(1)
														}
													}
												}
												v161 = int32(0)
												if v161 < v160 {
													v164 = v160
												} else {
													v164 = v161
												}
												v167 = v164
												return v167
											}
										}
									} else {
										v148 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v148)
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
										v152 = v150
										if v152 == int32(0) {
											v160 = int32(-173)
										} else {
											v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 2))))
											if v156 != 0 {
												v160 = int32(0)
											} else {
												v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 2060, 2))))
												if v157 != 0 {
													v160 = int32(0)
												} else {
													v160 = int32(1)
												}
											}
										}
										v161 = int32(0)
										if v161 < v160 {
											v164 = v160
										} else {
											v164 = v161
										}
										v167 = v164
										return v167
									}
								}
							}
						} else {
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							if v102 != 0 {
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
								if v103 == int32(0) {
									v170 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v170)
									return v170
								} else {
									v107 = v8 + int32(4120)
									v108 = int32(0)
									v117 = base.B2i32(v103 == v108) | base.B2i32(v107 == v108)
									if v117 != 0 {
										v118 = int32(-98)
									} else {
										v118 = v108
									}
									v120 = base.B2i32(v103 == v107)
									if v103 == v107 {
										v121 = v118
									} else {
										v121 = int32(-98)
									}
									if v103 == v107 {
										v145 = v121
									} else {
										if v117 != 0 {
											v145 = v121
										} else {
											v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
											v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 2, 2))))
											if base.Ui32(v124) < base.Ui32(v123) {
												v145 = int32(-98)
											} else {
												if v123 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4))) = int32(0)
												} else {
													v131 = v123 << (uint(int32(2)) % 32)
													if v131 == int32(0) {
													} else {
														base.MemoryCopy(m, v8+int32(4128), v103+int32(8), v131)
													}
												}
												v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 2))) = uint16(v140)
												v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 1))) = uint8(v142)
												v145 = int32(0)
											}
										}
									}
									if v145 != 0 {
										v170 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v170)
										return v170
									} else {
										v148 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v148)
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
										v152 = v150
										if v152 == int32(0) {
											v160 = int32(-173)
										} else {
											v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 2))))
											if v156 != 0 {
												v160 = int32(0)
											} else {
												v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 2060, 2))))
												if v157 != 0 {
													v160 = int32(0)
												} else {
													v160 = int32(1)
												}
											}
										}
										v161 = int32(0)
										if v161 < v160 {
											v164 = v160
										} else {
											v164 = v161
										}
										v167 = v164
										return v167
									}
								}
							} else {
								v148 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v148)
								v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
								v152 = v150
								if v152 == int32(0) {
									v160 = int32(-173)
								} else {
									v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 2))))
									if v156 != 0 {
										v160 = int32(0)
									} else {
										v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 2060, 2))))
										if v157 != 0 {
											v160 = int32(0)
										} else {
											v160 = int32(1)
										}
									}
								}
								v161 = int32(0)
								if v161 < v160 {
									v164 = v160
								} else {
									v164 = v161
								}
								v167 = v164
								return v167
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_EC_curve_nist2nid(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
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
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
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
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v582 int32
	_ = v582
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8820074, 0, 1))))
	if v9 == int32(0) {
		v32 = v8
		v33 = v9
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return v618
L2:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 8, 4)))
	v618 = v617
	goto L1
L3:
	;
	if v33-v32 == int32(0) {
		v615 = int32(18529408)
		goto L2
	} else {
		goto L11
	}
L4:
	;
	goto L3
L5:
	;
	if v8 != v9 {
		v32 = v8
		v33 = v9
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v17 = int32(8820075)
	v18 = l0 + int32(1)
	goto L7
L7:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v22 == int32(0) {
		v32 = v21
		v33 = v22
		goto L4
	} else {
		goto L9
	}
L8:
	;
	v32 = v21
	v33 = v22
	goto L4
L9:
	;
	v25 = int32(1)
	if v21 == v22 {
		v17 = v17 + v25
		v18 = v18 + v25
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8816493, 0, 1))))
	if v41 == int32(0) {
		v64 = v40
		v65 = v41
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v65-v64 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L13:
	;
	goto L12
L14:
	;
	if v40 != v41 {
		v64 = v40
		v65 = v41
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v49 = int32(8816494)
	v50 = l0 + int32(1)
	goto L16
L16:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if v54 == int32(0) {
		v64 = v53
		v65 = v54
		goto L13
	} else {
		goto L18
	}
L17:
	;
	v64 = v53
	v65 = v54
	goto L13
L18:
	;
	v57 = int32(1)
	if v53 == v54 {
		v49 = v49 + v57
		v50 = v50 + v57
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v615 = int32(18529424)
	goto L2
L21:
	;
	goto L22
L22:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8815785, 0, 1))))
	if v75 == int32(0) {
		v98 = v74
		v99 = v75
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v99-v98 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L24:
	;
	goto L23
L25:
	;
	if v74 != v75 {
		v98 = v74
		v99 = v75
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v83 = int32(8815786)
	v84 = l0 + int32(1)
	goto L27
L27:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	if v88 == int32(0) {
		v98 = v87
		v99 = v88
		goto L24
	} else {
		goto L29
	}
L28:
	;
	v98 = v87
	v99 = v88
	goto L24
L29:
	;
	v91 = int32(1)
	if v87 == v88 {
		v83 = v83 + v91
		v84 = v84 + v91
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	v615 = int32(18529440)
	goto L2
L32:
	;
	goto L33
L33:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813228, 0, 1))))
	if v109 == int32(0) {
		v132 = v108
		v133 = v109
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v133-v132 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L35:
	;
	goto L34
L36:
	;
	if v108 != v109 {
		v132 = v108
		v133 = v109
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v117 = int32(8813229)
	v118 = l0 + int32(1)
	goto L38
L38:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	if v122 == int32(0) {
		v132 = v121
		v133 = v122
		goto L35
	} else {
		goto L40
	}
L39:
	;
	v132 = v121
	v133 = v122
	goto L35
L40:
	;
	v125 = int32(1)
	if v121 == v122 {
		v117 = v117 + v125
		v118 = v118 + v125
		goto L38
	} else {
		goto L41
	}
L41:
	;
	goto L39
L42:
	;
	v615 = int32(18529456)
	goto L2
L43:
	;
	goto L44
L44:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8810623, 0, 1))))
	if v143 == int32(0) {
		v166 = v142
		v167 = v143
		goto L46
	} else {
		goto L47
	}
L45:
	;
	if v167-v166 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L46:
	;
	goto L45
L47:
	;
	if v142 != v143 {
		v166 = v142
		v167 = v143
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v151 = int32(8810624)
	v152 = l0 + int32(1)
	goto L49
L49:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))))
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if v156 == int32(0) {
		v166 = v155
		v167 = v156
		goto L46
	} else {
		goto L51
	}
L50:
	;
	v166 = v155
	v167 = v156
	goto L46
L51:
	;
	v159 = int32(1)
	if v155 == v156 {
		v151 = v151 + v159
		v152 = v152 + v159
		goto L49
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	v615 = int32(18529472)
	goto L2
L54:
	;
	goto L55
L55:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812817, 0, 1))))
	if v177 == int32(0) {
		v200 = v176
		v201 = v177
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if v201-v200 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L57:
	;
	goto L56
L58:
	;
	if v176 != v177 {
		v200 = v176
		v201 = v177
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v185 = int32(8812818)
	v186 = l0 + int32(1)
	goto L60
L60:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))))
	if v190 == int32(0) {
		v200 = v189
		v201 = v190
		goto L57
	} else {
		goto L62
	}
L61:
	;
	v200 = v189
	v201 = v190
	goto L57
L62:
	;
	v193 = int32(1)
	if v189 == v190 {
		v185 = v185 + v193
		v186 = v186 + v193
		goto L60
	} else {
		goto L63
	}
L63:
	;
	goto L61
L64:
	;
	v615 = int32(18529488)
	goto L2
L65:
	;
	goto L66
L66:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8818042, 0, 1))))
	if v211 == int32(0) {
		v234 = v210
		v235 = v211
		goto L68
	} else {
		goto L69
	}
L67:
	;
	if v235-v234 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L68:
	;
	goto L67
L69:
	;
	if v210 != v211 {
		v234 = v210
		v235 = v211
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v219 = int32(8818043)
	v220 = l0 + int32(1)
	goto L71
L71:
	;
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))))
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	if v224 == int32(0) {
		v234 = v223
		v235 = v224
		goto L68
	} else {
		goto L73
	}
L72:
	;
	v234 = v223
	v235 = v224
	goto L68
L73:
	;
	v227 = int32(1)
	if v223 == v224 {
		v219 = v219 + v227
		v220 = v220 + v227
		goto L71
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	v615 = int32(18529504)
	goto L2
L76:
	;
	goto L77
L77:
	;
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8820080, 0, 1))))
	if v245 == int32(0) {
		v268 = v244
		v269 = v245
		goto L79
	} else {
		goto L80
	}
L78:
	;
	if v269-v268 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L79:
	;
	goto L78
L80:
	;
	if v244 != v245 {
		v268 = v244
		v269 = v245
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v253 = int32(8820081)
	v254 = l0 + int32(1)
	goto L82
L82:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))))
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 1))))
	if v258 == int32(0) {
		v268 = v257
		v269 = v258
		goto L79
	} else {
		goto L84
	}
L83:
	;
	v268 = v257
	v269 = v258
	goto L79
L84:
	;
	v261 = int32(1)
	if v257 == v258 {
		v253 = v253 + v261
		v254 = v254 + v261
		goto L82
	} else {
		goto L85
	}
L85:
	;
	goto L83
L86:
	;
	v615 = int32(18529520)
	goto L2
L87:
	;
	goto L88
L88:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8815791, 0, 1))))
	if v279 == int32(0) {
		v302 = v278
		v303 = v279
		goto L90
	} else {
		goto L91
	}
L89:
	;
	if v303-v302 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L90:
	;
	goto L89
L91:
	;
	if v278 != v279 {
		v302 = v278
		v303 = v279
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v287 = int32(8815792)
	v288 = l0 + int32(1)
	goto L93
L93:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 1))))
	if v292 == int32(0) {
		v302 = v291
		v303 = v292
		goto L90
	} else {
		goto L95
	}
L94:
	;
	v302 = v291
	v303 = v292
	goto L90
L95:
	;
	v295 = int32(1)
	if v291 == v292 {
		v287 = v287 + v295
		v288 = v288 + v295
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	v615 = int32(18529536)
	goto L2
L98:
	;
	goto L99
L99:
	;
	v312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813234, 0, 1))))
	if v313 == int32(0) {
		v336 = v312
		v337 = v313
		goto L101
	} else {
		goto L102
	}
L100:
	;
	if v337-v336 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L101:
	;
	goto L100
L102:
	;
	if v312 != v313 {
		v336 = v312
		v337 = v313
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v321 = int32(8813235)
	v322 = l0 + int32(1)
	goto L104
L104:
	;
	v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))))
	v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 1))))
	if v326 == int32(0) {
		v336 = v325
		v337 = v326
		goto L101
	} else {
		goto L106
	}
L105:
	;
	v336 = v325
	v337 = v326
	goto L101
L106:
	;
	v329 = int32(1)
	if v325 == v326 {
		v321 = v321 + v329
		v322 = v322 + v329
		goto L104
	} else {
		goto L107
	}
L107:
	;
	goto L105
L108:
	;
	v615 = int32(18529552)
	goto L2
L109:
	;
	goto L110
L110:
	;
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8810629, 0, 1))))
	if v347 == int32(0) {
		v370 = v346
		v371 = v347
		goto L112
	} else {
		goto L113
	}
L111:
	;
	if v371-v370 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L112:
	;
	goto L111
L113:
	;
	if v346 != v347 {
		v370 = v346
		v371 = v347
		goto L112
	} else {
		goto L114
	}
L114:
	;
	v355 = int32(8810630)
	v356 = l0 + int32(1)
	goto L115
L115:
	;
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 1))))
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
	if v360 == int32(0) {
		v370 = v359
		v371 = v360
		goto L112
	} else {
		goto L117
	}
L116:
	;
	v370 = v359
	v371 = v360
	goto L112
L117:
	;
	v363 = int32(1)
	if v359 == v360 {
		v355 = v355 + v363
		v356 = v356 + v363
		goto L115
	} else {
		goto L118
	}
L118:
	;
	goto L116
L119:
	;
	v615 = int32(18529568)
	goto L2
L120:
	;
	goto L121
L121:
	;
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8810635, 0, 1))))
	if v381 == int32(0) {
		v404 = v380
		v405 = v381
		goto L123
	} else {
		goto L124
	}
L122:
	;
	if v405-v404 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L123:
	;
	goto L122
L124:
	;
	if v380 != v381 {
		v404 = v380
		v405 = v381
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v389 = int32(8810636)
	v390 = l0 + int32(1)
	goto L126
L126:
	;
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 1))))
	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))))
	if v394 == int32(0) {
		v404 = v393
		v405 = v394
		goto L123
	} else {
		goto L128
	}
L127:
	;
	v404 = v393
	v405 = v394
	goto L123
L128:
	;
	v397 = int32(1)
	if v393 == v394 {
		v389 = v389 + v397
		v390 = v390 + v397
		goto L126
	} else {
		goto L129
	}
L129:
	;
	goto L127
L130:
	;
	v615 = int32(18529584)
	goto L2
L131:
	;
	goto L132
L132:
	;
	v414 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812823, 0, 1))))
	if v415 == int32(0) {
		v438 = v414
		v439 = v415
		goto L134
	} else {
		goto L135
	}
L133:
	;
	if v439-v438 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L134:
	;
	goto L133
L135:
	;
	if v414 != v415 {
		v438 = v414
		v439 = v415
		goto L134
	} else {
		goto L136
	}
L136:
	;
	v423 = int32(8812824)
	v424 = l0 + int32(1)
	goto L137
L137:
	;
	v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 1))))
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 1))))
	if v428 == int32(0) {
		v438 = v427
		v439 = v428
		goto L134
	} else {
		goto L139
	}
L138:
	;
	v438 = v427
	v439 = v428
	goto L134
L139:
	;
	v431 = int32(1)
	if v427 == v428 {
		v423 = v423 + v431
		v424 = v424 + v431
		goto L137
	} else {
		goto L140
	}
L140:
	;
	goto L138
L141:
	;
	v615 = int32(18529600)
	goto L2
L142:
	;
	goto L143
L143:
	;
	v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8816139, 0, 1))))
	if v449 == int32(0) {
		v472 = v448
		v473 = v449
		goto L145
	} else {
		goto L146
	}
L144:
	;
	if v473-v472 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L145:
	;
	goto L144
L146:
	;
	if v448 != v449 {
		v472 = v448
		v473 = v449
		goto L145
	} else {
		goto L147
	}
L147:
	;
	v457 = int32(8816140)
	v458 = l0 + int32(1)
	goto L148
L148:
	;
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 1))))
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 1))))
	if v462 == int32(0) {
		v472 = v461
		v473 = v462
		goto L145
	} else {
		goto L150
	}
L149:
	;
	v472 = v461
	v473 = v462
	goto L145
L150:
	;
	v465 = int32(1)
	if v461 == v462 {
		v457 = v457 + v465
		v458 = v458 + v465
		goto L148
	} else {
		goto L151
	}
L151:
	;
	goto L149
L152:
	;
	v615 = int32(18529616)
	goto L2
L153:
	;
	goto L154
L154:
	;
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v483 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8816712, 0, 1))))
	if v483 == int32(0) {
		v506 = v482
		v507 = v483
		goto L156
	} else {
		goto L157
	}
L155:
	;
	if v507-v506 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L156:
	;
	goto L155
L157:
	;
	if v482 != v483 {
		v506 = v482
		v507 = v483
		goto L156
	} else {
		goto L158
	}
L158:
	;
	v491 = int32(8816713)
	v492 = l0 + int32(1)
	goto L159
L159:
	;
	v495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 1))))
	v496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 1))))
	if v496 == int32(0) {
		v506 = v495
		v507 = v496
		goto L156
	} else {
		goto L161
	}
L160:
	;
	v506 = v495
	v507 = v496
	goto L156
L161:
	;
	v499 = int32(1)
	if v495 == v496 {
		v491 = v491 + v499
		v492 = v492 + v499
		goto L159
	} else {
		goto L162
	}
L162:
	;
	goto L160
L163:
	;
	v615 = int32(18529632)
	goto L2
L164:
	;
	goto L165
L165:
	;
	v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v517 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8816754, 0, 1))))
	if v517 == int32(0) {
		v540 = v516
		v541 = v517
		goto L167
	} else {
		goto L168
	}
L166:
	;
	if v541-v540 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L167:
	;
	goto L166
L168:
	;
	if v516 != v517 {
		v540 = v516
		v541 = v517
		goto L167
	} else {
		goto L169
	}
L169:
	;
	v525 = int32(8816755)
	v526 = l0 + int32(1)
	goto L170
L170:
	;
	v529 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 1))))
	v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 0, 1))))
	if v530 == int32(0) {
		v540 = v529
		v541 = v530
		goto L167
	} else {
		goto L172
	}
L171:
	;
	v540 = v529
	v541 = v530
	goto L167
L172:
	;
	v533 = int32(1)
	if v529 == v530 {
		v525 = v525 + v533
		v526 = v526 + v533
		goto L170
	} else {
		goto L173
	}
L173:
	;
	goto L171
L174:
	;
	v615 = int32(18529648)
	goto L2
L175:
	;
	goto L176
L176:
	;
	v550 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v551 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8816780, 0, 1))))
	if v551 == int32(0) {
		v574 = v550
		v575 = v551
		goto L178
	} else {
		goto L179
	}
L177:
	;
	if v575-v574 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L178:
	;
	goto L177
L179:
	;
	if v550 != v551 {
		v574 = v550
		v575 = v551
		goto L178
	} else {
		goto L180
	}
L180:
	;
	v559 = int32(8816781)
	v560 = l0 + int32(1)
	goto L181
L181:
	;
	v563 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 0, 1))))
	v564 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 1))))
	if v564 == int32(0) {
		v574 = v563
		v575 = v564
		goto L178
	} else {
		goto L183
	}
L182:
	;
	v574 = v563
	v575 = v564
	goto L178
L183:
	;
	v567 = int32(1)
	if v563 == v564 {
		v559 = v559 + v567
		v560 = v560 + v567
		goto L181
	} else {
		goto L184
	}
L184:
	;
	goto L182
L185:
	;
	v615 = int32(18529664)
	goto L2
L186:
	;
	goto L187
L187:
	;
	v582 = int32(0)
	v586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8816874, 0, 1))))
	if v587 == v582 {
		v610 = v586
		v611 = v587
		goto L189
	} else {
		goto L190
	}
L188:
	;
	if v611-v610 != 0 {
		v618 = v582
		goto L1
	} else {
		goto L196
	}
L189:
	;
	goto L188
L190:
	;
	if v586 != v587 {
		v610 = v586
		v611 = v587
		goto L189
	} else {
		goto L191
	}
L191:
	;
	v595 = int32(8816875)
	v596 = l0 + int32(1)
	goto L192
L192:
	;
	v599 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 1))))
	v600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 1))))
	if v600 == int32(0) {
		v610 = v599
		v611 = v600
		goto L189
	} else {
		goto L194
	}
L193:
	;
	v610 = v599
	v611 = v600
	goto L189
L194:
	;
	v603 = int32(1)
	if v599 == v600 {
		v595 = v595 + v603
		v596 = v596 + v603
		goto L192
	} else {
		goto L195
	}
L195:
	;
	goto L193
L196:
	;
	v615 = int32(18529680)
	goto L2
}
