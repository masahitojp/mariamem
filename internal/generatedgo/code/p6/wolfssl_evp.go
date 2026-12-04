package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_EVP_CIPHER_CTX_block_size(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v2 = int32(0)
	if l0 == v2 {
		v17 = v2
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
		if base.B2i32(base.Ui32(int32(13)) <= base.Ui32(v6-int32(1)))&base.B2i32(base.Ui32(int32(2)) < base.Ui32(v6-int32(21))) != 0 {
			v17 = v2
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v17 = v16
		}
	}
	return v17
}
func F_wolfSSL_EVP_CIPHER_CTX_cipher(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	v2 = int32(0)
	if l0 == v2 {
		v30 = v2
	} else {
		v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
		v7 = v5 - int32(1)
		if base.Ui32(int32(38)) < base.Ui32(v7&int32(255)) {
			v30 = v2
		} else {
			if base.I32_wrap_i64(int64(base.Ui64(int64(412324208639))>>(uint(base.I64_extend_i32_u(v7))%64)))&int32(1) == int32(0) {
				v30 = v2
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7&int32(255)<<(uint(int32(2))%32)+int32(18535960))), 0, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
				v28 = F_wolfSSL_EVP_get_cipherbyname(m, v27)
				mBase = m.M
				v30 = v28
			}
		}
	}
	return v30
}
func F_wolfSSL_EVP_CIPHER_CTX_key_length(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		return v6
	}
}
func F_wolfSSL_EVP_CIPHER_CTX_mode(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		return v6 & int32(7)
	}
}
func F_wolfSSL_EVP_CIPHER_CTX_set_key_length(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_EVP_CIPHER_block_size(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	v2 = int32(0)
	if l0 == v2 {
		v107 = v2
	} else {
		if l0 == int32(0) {
			v98 = int32(0)
		} else {
			v9 = F_strcmp(m, l0, int32(15929477))
			mBase = m.M
			if v9 == int32(0) {
				v98 = int32(10)
			} else {
				v14 = F_strcmp(m, l0, int32(15929485))
				mBase = m.M
				if v14 == int32(0) {
					v98 = int32(12)
				} else {
					v19 = F_strcmp(m, l0, int32(15921872))
					mBase = m.M
					if v19 == int32(0) {
						v98 = int32(11)
					} else {
						v24 = F_strcmp(m, l0, int32(15921880))
						mBase = m.M
						if v24 == int32(0) {
							v98 = int32(13)
						} else {
							v29 = F_strcmp(m, l0, int32(15929441))
							mBase = m.M
							if v29 == int32(0) {
								v98 = int32(1)
							} else {
								v34 = F_strcmp(m, l0, int32(15929453))
								mBase = m.M
								if v34 == int32(0) {
									v98 = int32(2)
								} else {
									v39 = F_strcmp(m, l0, int32(15929465))
									mBase = m.M
									if v39 == int32(0) {
										v98 = int32(3)
									} else {
										v44 = F_strcmp(m, l0, int32(15921893))
										mBase = m.M
										if v44 == int32(0) {
											v98 = int32(21)
										} else {
											v49 = F_strcmp(m, l0, int32(15921905))
											mBase = m.M
											if v49 == int32(0) {
												v98 = int32(22)
											} else {
												v54 = F_strcmp(m, l0, int32(15921917))
												mBase = m.M
												if v54 == int32(0) {
													v98 = int32(23)
												} else {
													v59 = F_strcmp(m, l0, int32(15921929))
													mBase = m.M
													if v59 == int32(0) {
														v98 = int32(4)
													} else {
														v64 = F_strcmp(m, l0, int32(15921941))
														mBase = m.M
														if v64 == int32(0) {
															v98 = int32(5)
														} else {
															v69 = F_strcmp(m, l0, int32(15921953))
															mBase = m.M
															if v69 == int32(0) {
																v98 = int32(6)
															} else {
																v74 = F_strcmp(m, l0, int32(15921965))
																mBase = m.M
																if v74 == int32(0) {
																	v98 = int32(7)
																} else {
																	v79 = F_strcmp(m, l0, int32(15921977))
																	mBase = m.M
																	if v79 == int32(0) {
																		v98 = int32(8)
																	} else {
																		v84 = F_strcmp(m, l0, int32(15921989))
																		mBase = m.M
																		if v84 == int32(0) {
																			v98 = int32(9)
																		} else {
																			v89 = F_strcmp(m, l0, int32(15922016))
																			mBase = m.M
																			if v89 == int32(0) {
																				v98 = int32(38)
																			} else {
																				v96 = F_strcmp(m, l0, int32(15922034))
																				mBase = m.M
																				if v96 != 0 {
																					v97 = int32(0)
																				} else {
																					v97 = int32(39)
																				}
																				v98 = v97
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
							}
						}
					}
				}
			}
		}
		v100 = v98 - int32(1)
		if base.Ui32(int32(38)) < base.Ui32(v100) {
			v107 = v2
		} else {
			v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(15930320))), 0, 1))))
			v107 = v105
		}
	}
	return v107
}
func F_wolfSSL_EVP_Digest(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	v7 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v7
	if l0 == v7 {
		v94 = v7
	} else {
		if l2 == int32(0) {
			v94 = v7
		} else {
			if l4 == int32(0) {
				v94 = v7
			} else {
				v21 = v10 + int32(12)
				v23 = v10 + int32(8)
				v24 = int32(0)
				v26 = F_strlen(m, l4)
				mBase = m.M
				if base.Ui32(v26) < base.Ui32(int32(3)) {
					v81 = v24
				} else {
					v29 = int32(4)
					v31 = F_strcmp(m, int32(8800273), l4)
					mBase = m.M
					if v31 == int32(0) {
						v71 = v29
						if v21 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v71
						} else {
						}
						v73 = F_wc_HashGetDigestSize(m, v71)
						mBase = m.M
						if v23 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v73
						} else {
						}
						v81 = int32(base.Ui32(v73^int32(-1)) >> (uint(int32(31)) % 32))
					} else {
						v35 = F_strcmp(m, int32(8819077), l4)
						mBase = m.M
						if v35 == int32(0) {
							v71 = v29
							if v21 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v71
							} else {
							}
							v73 = F_wc_HashGetDigestSize(m, v71)
							mBase = m.M
							if v23 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v73
							} else {
							}
							v81 = int32(base.Ui32(v73^int32(-1)) >> (uint(int32(31)) % 32))
						} else {
							v39 = F_strcmp(m, int32(8814951), l4)
							mBase = m.M
							if v39 == int32(0) {
								v71 = int32(5)
								if v21 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v71
								} else {
								}
								v73 = F_wc_HashGetDigestSize(m, v71)
								mBase = m.M
								if v23 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v73
								} else {
								}
								v81 = int32(base.Ui32(v73^int32(-1)) >> (uint(int32(31)) % 32))
							} else {
								v44 = F_strcmp(m, int32(8812339), l4)
								mBase = m.M
								if v44 == int32(0) {
									v71 = int32(6)
									if v21 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v71
									} else {
									}
									v73 = F_wc_HashGetDigestSize(m, v71)
									mBase = m.M
									if v23 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v73
									} else {
									}
									v81 = int32(base.Ui32(v73^int32(-1)) >> (uint(int32(31)) % 32))
								} else {
									v49 = F_strcmp(m, int32(8814540), l4)
									mBase = m.M
									if v49 == int32(0) {
										v71 = int32(7)
										if v21 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v71
										} else {
										}
										v73 = F_wc_HashGetDigestSize(m, v71)
										mBase = m.M
										if v23 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v73
										} else {
										}
										v81 = int32(base.Ui32(v73^int32(-1)) >> (uint(int32(31)) % 32))
									} else {
										v54 = F_strcmp(m, int32(8817854), l4)
										mBase = m.M
										if v54 == int32(0) {
											v71 = int32(8)
											if v21 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v71
											} else {
											}
											v73 = F_wc_HashGetDigestSize(m, v71)
											mBase = m.M
											if v23 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v73
											} else {
											}
											v81 = int32(base.Ui32(v73^int32(-1)) >> (uint(int32(31)) % 32))
										} else {
											v59 = F_strcmp(m, int32(8814979), l4)
											mBase = m.M
											if v59 == int32(0) {
												v71 = int32(16)
												if v21 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v71
												} else {
												}
												v73 = F_wc_HashGetDigestSize(m, v71)
												mBase = m.M
												if v23 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v73
												} else {
												}
												v81 = int32(base.Ui32(v73^int32(-1)) >> (uint(int32(31)) % 32))
											} else {
												v64 = F_strcmp(m, int32(8812438), l4)
												mBase = m.M
												if v64 == int32(0) {
													v71 = int32(17)
													if v21 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v71
													} else {
													}
													v73 = F_wc_HashGetDigestSize(m, v71)
													mBase = m.M
													if v23 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v73
													} else {
													}
													v81 = int32(base.Ui32(v73^int32(-1)) >> (uint(int32(31)) % 32))
												} else {
													v69 = F_strcmp(m, int32(8813334), l4)
													mBase = m.M
													if v69 != 0 {
														v81 = v24
													} else {
														v71 = int32(3)
														if v21 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v71
														} else {
														}
														v73 = F_wc_HashGetDigestSize(m, v71)
														mBase = m.M
														if v23 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v73
														} else {
														}
														v81 = int32(base.Ui32(v73^int32(-1)) >> (uint(int32(31)) % 32))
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
				if v81 == int32(0) {
					v94 = v7
				} else {
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
					v88 = F_wc_Hash_ex(m, v84, l0, l1, l2, v85, int32(0), int32(-2))
					mBase = m.M
					if v88 != 0 {
						v94 = v7
					} else {
						v89 = int32(1)
						if l3 == int32(0) {
							v94 = v89
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v85
							v94 = v89
						}
					}
				}
			}
		}
	}
	m.G0 = v10 + int32(16)
	return v94
}
func F_wolfSSL_EVP_DigestFinal_Common(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70, v70__h uint64
	_, _ = v70, v70__h
	var v71 int32
	_ = v71
	var v77, v77__h uint64
	_, _ = v77, v77__h
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v130 int32
	_ = v130
	var v142 int32
	_ = v142
	var v154 int32
	_ = v154
	var v166 int32
	_ = v166
	var v178 int32
	_ = v178
	var v188 int32
	_ = v188
	var v191 int64
	_ = v191
	var v193 int32
	_ = v193
	var v194, v194__h uint64
	_, _ = v194, v194__h
	var v202, v202__h uint64
	_, _ = v202, v202__h
	var v205, v205__h uint64
	_, _ = v205, v205__h
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v279 int32
	_ = v279
	var v291 int32
	_ = v291
	var v303 int32
	_ = v303
	var v315 int32
	_ = v315
	var v327 int32
	_ = v327
	var v339 int32
	_ = v339
	var v352, v352__h uint64
	_, _ = v352, v352__h
	var v355 int32
	_ = v355
	var v356, v356__h uint64
	_, _ = v356, v356__h
	var v359, v359__h uint64
	_, _ = v359, v359__h
	var v362, v362__h uint64
	_, _ = v362, v362__h
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v411 int32
	_ = v411
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418, v418__h uint64
	_, _ = v418, v418__h
	var v421 int32
	_ = v421
	var v422, v422__h uint64
	_, _ = v422, v422__h
	var v425 int32
	_ = v425
	var v426, v426__h uint64
	_, _ = v426, v426__h
	var v429, v429__h uint64
	_, _ = v429, v429__h
	var v432, v432__h uint64
	_, _ = v432, v432__h
	var v435, v435__h uint64
	_, _ = v435, v435__h
	var v438, v438__h uint64
	_, _ = v438, v438__h
	var v444, v444__h uint64
	_, _ = v444, v444__h
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v488 int32
	_ = v488
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495, v495__h uint64
	_, _ = v495, v495__h
	var v498 int32
	_ = v498
	var v499, v499__h uint64
	_, _ = v499, v499__h
	var v502 int32
	_ = v502
	var v503, v503__h uint64
	_, _ = v503, v503__h
	var v506 int32
	_ = v506
	var v507, v507__h uint64
	_, _ = v507, v507__h
	var v510, v510__h uint64
	_, _ = v510, v510__h
	var v513, v513__h uint64
	_, _ = v513, v513__h
	var v516, v516__h uint64
	_, _ = v516, v516__h
	var v519, v519__h uint64
	_, _ = v519, v519__h
	var v525, v525__h uint64
	_, _ = v525, v525__h
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v557 int32
	_ = v557
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v569 int32
	_ = v569
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v577 int64
	_ = v577
	var v579 int32
	_ = v579
	var v580, v580__h uint64
	_, _ = v580, v580__h
	var v583, v583__h uint64
	_, _ = v583, v583__h
	var v586, v586__h uint64
	_, _ = v586, v586__h
	var v589, v589__h uint64
	_, _ = v589, v589__h
	var v592, v592__h uint64
	_, _ = v592, v592__h
	var v598, v598__h uint64
	_, _ = v598, v598__h
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v628 int32
	_ = v628
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v640 int32
	_ = v640
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647, v647__h uint64
	_, _ = v647, v647__h
	var v650 int32
	_ = v650
	var v651, v651__h uint64
	_, _ = v651, v651__h
	var v654, v654__h uint64
	_, _ = v654, v654__h
	var v657, v657__h uint64
	_, _ = v657, v657__h
	var v660, v660__h uint64
	_, _ = v660, v660__h
	var v663, v663__h uint64
	_, _ = v663, v663__h
	var v669, v669__h uint64
	_, _ = v669, v669__h
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v684 int32
	_ = v684
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v699 int32
	_ = v699
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v711 int32
	_ = v711
	switch l3 - int32(3) {
	case 0:
		v12 = int32(-173)
		if l0 == int32(0) {
			v82 = v12
		} else {
			if l1 == int32(0) {
				v82 = v12
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if base.Ui32(int32(63)) < base.Ui32(v18) {
					v82 = int32(-132)
				} else {
					v22 = l0 + int32(12)
					v24 = int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v18)), 0, 1))) = uint8(v24)
					v27 = v18 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v27
					if base.Ui32(int32(56)) <= base.Ui32(v18) {
						if v18 == int32(63) {
						} else {
							v34 = v18 ^ int32(63)
							if v34 == int32(0) {
							} else {
								base.MemoryFill(m, v27+v22, int32(0), v34)
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(64)
						F_Transform_1(m, l0, v22)
						mBase = m.M
						v44 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v44
						v47 = v44
					} else {
						v47 = v27
					}
					v51 = int32(56) - v47
					if v51 != 0 {
						base.MemoryFill(m, v47+v22, int32(0), v51)
					} else {
					}
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v56 = int32(3)
					v57 = v55 << (uint(v56) % 32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v57
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v57
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v65 = v60<<(uint(v56)%32) | int32(base.Ui32(v55)>>(uint(int32(29))%32))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v65
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v65
					F_Transform_1(m, l0, v22)
					mBase = m.M
					v69 = int32(76)
					v71 = int32(0)
					base.Simd_p_fx24(m, l0, l1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v71
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
					v77, v77__h = 0xefcdab8967452301, 0x1032547698badcfe
					base.Simd_p_v128_store(m, l0, v69, v77, v77__h)
					v82 = int32(0)
				}
			}
		}
		v84 = int32(0)
		v85 = base.B2i32(v82 == v84)
		if l2 == v84 {
			v711 = v85
			return v711
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(16)
			return v85
		}
	case 1:
		v91 = F_wc_ShaFinal(m, l0, l1)
		mBase = m.M
		v92 = int32(0)
		v93 = base.B2i32(v91 == v92)
		if l2 == v92 {
			v711 = v93
			return v711
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(20)
			return v93
		}
	case 2:
		v100 = int32(-173)
		if l0 == int32(0) {
			v208 = v100
		} else {
			if l1 == int32(0) {
				v208 = v100
			} else {
				v105 = F_Sha256Final(m, l0)
				mBase = m.M
				if v105 != 0 {
					v208 = v105
				} else {
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v107 = int32(16)
					v110 = int32(-16711936)
					v112 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v106^base.I32_rotr(v106, v107))&v110)>>(uint(v112)%32)) ^ base.I32_rotr(v106, v112)
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v118^base.I32_rotr(v118, v107))&v110)>>(uint(v112)%32)) ^ base.I32_rotr(v118, v112)
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v130^base.I32_rotr(v130, v107))&v110)>>(uint(v112)%32)) ^ base.I32_rotr(v130, v112)
					v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v142^base.I32_rotr(v142, v107))&v110)>>(uint(v112)%32)) ^ base.I32_rotr(v142, v112)
					v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v154^base.I32_rotr(v154, v107))&v110)>>(uint(v112)%32)) ^ base.I32_rotr(v154, v112)
					v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v166^base.I32_rotr(v166, v107))&v110)>>(uint(v112)%32)) ^ base.I32_rotr(v166, v112)
					v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v188 = int32(base.Ui32((v178^base.I32_rotr(v178, v107))&v110)>>(uint(v112)%32)) ^ base.I32_rotr(v178, v112)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v188
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v188
					v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v191
					v193 = int32(0)
					base.Simd_p_fx0(m, l0, l1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v193
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
					v202, v202__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
					base.Simd_p_v128_store(m, l0, v193, v202, v202__h)
					v205, v205__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
					base.Simd_p_v128_store(m, l0, v107, v205, v205__h)
					v208 = v193
				}
			}
		}
		if l0 != 0 {
			v211 = base.AtomicFence(m)
			v213 = l0 & int32(3)
			if v213 == int32(0) {
				base.MemoryFill(m, l0, int32(0), int32(112))
			} else {
				v220 = int32(4) - v213
				if v220 != 0 {
					base.MemoryFill(m, l0, int32(0), v220)
				} else {
				}
				v223 = l0 + v220
				v224 = int32(0)
				base.MemoryFill(m, v223, v224, int32(108))
				if v213 == v224 {
				} else {
					if v213 == int32(0) {
					} else {
						base.MemoryFill(m, v223+int32(108), int32(0), v213)
					}
				}
			}
			v237 = base.AtomicFence(m)
		} else {
		}
		v241 = int32(0)
		v242 = base.B2i32(v208 == v241)
		if l2 == v241 {
			v711 = v242
			return v711
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(28)
			return v242
		}
	case 3:
		v249 = int32(-173)
		if l0 == int32(0) {
			v370 = v249
		} else {
			if l1 == int32(0) {
				v370 = v249
			} else {
				v254 = F_Sha256Final(m, l0)
				mBase = m.M
				if v254 != 0 {
					v370 = v254
				} else {
					v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v256 = int32(16)
					v259 = int32(-16711936)
					v261 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v255^base.I32_rotr(v255, v256))&v259)>>(uint(v261)%32)) ^ base.I32_rotr(v255, v261)
					v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v267^base.I32_rotr(v267, v256))&v259)>>(uint(v261)%32)) ^ base.I32_rotr(v267, v261)
					v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(base.Ui32((v279^base.I32_rotr(v279, v256))&v259)>>(uint(v261)%32)) ^ base.I32_rotr(v279, v261)
					v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(base.Ui32((v291^base.I32_rotr(v291, v256))&v259)>>(uint(v261)%32)) ^ base.I32_rotr(v291, v261)
					v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v303^base.I32_rotr(v303, v256))&v259)>>(uint(v261)%32)) ^ base.I32_rotr(v303, v261)
					v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v315^base.I32_rotr(v315, v256))&v259)>>(uint(v261)%32)) ^ base.I32_rotr(v315, v261)
					v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v327^base.I32_rotr(v327, v256))&v259)>>(uint(v261)%32)) ^ base.I32_rotr(v327, v261)
					v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v339^base.I32_rotr(v339, v256))&v259)>>(uint(v261)%32)) ^ base.I32_rotr(v339, v261)
					v355 = int32(0)
					v359, v359__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
					v362, v362__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
					base.Simd_p_fx59(m, l0, l1, v359, v359__h, v362, v362__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v355
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
					v370 = v355
				}
			}
		}
		if l0 != 0 {
			v373 = base.AtomicFence(m)
			v375 = l0 & int32(3)
			if v375 == int32(0) {
				base.MemoryFill(m, l0, int32(0), int32(112))
			} else {
				v382 = int32(4) - v375
				if v382 != 0 {
					base.MemoryFill(m, l0, int32(0), v382)
				} else {
				}
				v385 = l0 + v382
				v386 = int32(0)
				base.MemoryFill(m, v385, v386, int32(108))
				if v375 == v386 {
				} else {
					if v375 == int32(0) {
					} else {
						base.MemoryFill(m, v385+int32(108), int32(0), v375)
					}
				}
			}
			v399 = base.AtomicFence(m)
		} else {
		}
		v403 = int32(0)
		v404 = base.B2i32(v370 == v403)
		if l2 == v403 {
			v711 = v404
			return v711
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(32)
			return v404
		}
	case 4:
		v411 = int32(-173)
		if l0 == int32(0) {
			v447 = v411
		} else {
			if l1 == int32(0) {
				v447 = v411
			} else {
				v416 = F_Sha512Final(m, l0)
				mBase = m.M
				if v416 != 0 {
					v447 = v416
				} else {
					v417 = int32(32)
					v421 = int32(16)
					v425 = int32(0)
					v429, v429__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
					v432, v432__h = 0x67332667ffc00b31, 0x8eb44a8768581511
					v435, v435__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
					v438, v438__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
					base.Simd_p_fx290(m, l0, l1, v429, v429__h, v432, v432__h, v435, v435__h, v438, v438__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v425
					v444, v444__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l0, int32(200), v444, v444__h)
					v447 = v425
				}
			}
		}
		if l0 != 0 {
			v450 = base.AtomicFence(m)
			v452 = l0 & int32(3)
			if v452 == int32(0) {
				base.MemoryFill(m, l0, int32(0), int32(224))
			} else {
				v459 = int32(4) - v452
				if v459 != 0 {
					base.MemoryFill(m, l0, int32(0), v459)
				} else {
				}
				v462 = l0 + v459
				v463 = int32(0)
				base.MemoryFill(m, v462, v463, int32(220))
				if v452 == v463 {
				} else {
					if v452 == int32(0) {
					} else {
						base.MemoryFill(m, v462+int32(220), int32(0), v452)
					}
				}
			}
			v476 = base.AtomicFence(m)
		} else {
		}
		v480 = int32(0)
		v481 = base.B2i32(v447 == v480)
		if l2 == v480 {
			v711 = v481
			return v711
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(48)
			return v481
		}
	case 5:
		v488 = int32(-173)
		if l0 == int32(0) {
			v528 = v488
		} else {
			if l1 == int32(0) {
				v528 = v488
			} else {
				v493 = F_Sha512Final(m, l0)
				mBase = m.M
				if v493 != 0 {
					v528 = v493
				} else {
					v494 = int32(48)
					v498 = int32(32)
					v502 = int32(16)
					v506 = int32(0)
					v510, v510__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
					v513, v513__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
					v516, v516__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
					v519, v519__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
					base.Simd_p_fx122(m, l0, l1, v510, v510__h, v513, v513__h, v516, v516__h, v519, v519__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v506
					v525, v525__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l0, int32(200), v525, v525__h)
					v528 = v506
				}
			}
		}
		if l0 != 0 {
			v531 = base.AtomicFence(m)
			v533 = l0 & int32(3)
			if v533 == int32(0) {
				base.MemoryFill(m, l0, int32(0), int32(224))
			} else {
				v540 = int32(4) - v533
				if v540 != 0 {
					base.MemoryFill(m, l0, int32(0), v540)
				} else {
				}
				v543 = l0 + v540
				v544 = int32(0)
				base.MemoryFill(m, v543, v544, int32(220))
				if v533 == v544 {
				} else {
					if v533 == int32(0) {
					} else {
						base.MemoryFill(m, v543+int32(220), int32(0), v533)
					}
				}
			}
			v557 = base.AtomicFence(m)
		} else {
		}
		v561 = int32(0)
		v562 = base.B2i32(v528 == v561)
		if l2 == v561 {
			v711 = v562
			return v711
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(64)
			return v562
		}
	default:
		v711 = int32(0)
		return v711
	case 11, 12, 15, 16, 17:
		v711 = int32(-174)
		return v711
	case 13:
		v569 = int32(-173)
		if l0 == int32(0) {
			v601 = v569
		} else {
			if l1 == int32(0) {
				v601 = v569
			} else {
				v574 = F_Sha512Final(m, l0)
				mBase = m.M
				if v574 != 0 {
					v601 = v574
				} else {
					v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v575
					v577 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v577
					v579 = int32(0)
					v583, v583__h = 0x3f9d85a86a1d36c8, 0x1112e6ad91d692a1
					v586, v586__h = 0xf6d2b697bd44da8, 0x77e36f7304c48942
					v589, v589__h = 0x8c3d37c819544da2, 0x73e1996689dcd4d6
					v592, v592__h = 0x1dfab7ae32ff9c82, 0x679dd514582f9fcf
					base.Simd_p_fx373(m, l0, l1, v583, v583__h, v586, v586__h, v589, v589__h, v592, v592__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v579
					v598, v598__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l0, int32(200), v598, v598__h)
					v601 = v579
				}
			}
		}
		if l0 != 0 {
			v604 = base.AtomicFence(m)
			v606 = l0 & int32(3)
			if v606 == int32(0) {
				base.MemoryFill(m, l0, int32(0), int32(224))
			} else {
				v613 = int32(4) - v606
				if v613 != 0 {
					base.MemoryFill(m, l0, int32(0), v613)
				} else {
				}
				v616 = l0 + v613
				v617 = int32(0)
				base.MemoryFill(m, v616, v617, int32(220))
				if v606 == v617 {
				} else {
					base.MemoryFill(m, v616+int32(220), int32(0), v606)
				}
			}
			v628 = base.AtomicFence(m)
		} else {
		}
		v632 = int32(0)
		v633 = base.B2i32(v601 == v632)
		if l2 == v632 {
			v711 = v633
			return v711
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(28)
			return v633
		}
	case 14:
		v640 = int32(-173)
		if l0 == int32(0) {
			v672 = v640
		} else {
			if l1 == int32(0) {
				v672 = v640
			} else {
				v645 = F_Sha512Final(m, l0)
				mBase = m.M
				if v645 != 0 {
					v672 = v645
				} else {
					v646 = int32(16)
					v650 = int32(0)
					v654, v654__h = 0x2b0199fc2c85b8aa, 0xeb72ddc81c52ca2
					v657, v657__h = 0x96283ee2a88effe3, 0xbe5e1e2553863992
					v660, v660__h = 0x22312194fc2bf72c, 0x9f555fa3c84c64c2
					v663, v663__h = 0x2393b86b6f53b151, 0x963877195940eabd
					base.Simd_p_fx61(m, l0, l1, v654, v654__h, v657, v657__h, v660, v660__h, v663, v663__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v650
					v669, v669__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l0, int32(200), v669, v669__h)
					v672 = v650
				}
			}
		}
		if l0 != 0 {
			v675 = base.AtomicFence(m)
			v677 = l0 & int32(3)
			if v677 == int32(0) {
				base.MemoryFill(m, l0, int32(0), int32(224))
			} else {
				v684 = int32(4) - v677
				if v684 != 0 {
					base.MemoryFill(m, l0, int32(0), v684)
				} else {
				}
				v687 = l0 + v684
				v688 = int32(0)
				base.MemoryFill(m, v687, v688, int32(220))
				if v677 == v688 {
				} else {
					base.MemoryFill(m, v687+int32(220), int32(0), v677)
				}
			}
			v699 = base.AtomicFence(m)
		} else {
		}
		v703 = int32(0)
		v704 = base.B2i32(v672 == v703)
		if l2 == v703 {
			v711 = v704
			return v711
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(32)
			return v704
		}
	}
}
func F_wolfSSL_EVP_DigestInit(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v164, v164__h uint64
	_, _ = v164, v164__h
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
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
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v212, v212__h uint64
	_, _ = v212, v212__h
	var v215, v215__h uint64
	_, _ = v215, v215__h
	var v216 int32
	_ = v216
	var v218, v218__h uint64
	_, _ = v218, v218__h
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v261, v261__h uint64
	_, _ = v261, v261__h
	var v264, v264__h uint64
	_, _ = v264, v264__h
	var v265 int32
	_ = v265
	var v267, v267__h uint64
	_, _ = v267, v267__h
	var v271 int32
	_ = v271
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
	var v310, v310__h uint64
	_, _ = v310, v310__h
	var v313, v313__h uint64
	_, _ = v313, v313__h
	var v316, v316__h uint64
	_, _ = v316, v316__h
	var v319, v319__h uint64
	_, _ = v319, v319__h
	var v320 int32
	_ = v320
	var v326, v326__h uint64
	_, _ = v326, v326__h
	var v330 int32
	_ = v330
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v371 int32
	_ = v371
	var v374, v374__h uint64
	_, _ = v374, v374__h
	var v377, v377__h uint64
	_, _ = v377, v377__h
	var v380, v380__h uint64
	_, _ = v380, v380__h
	var v383, v383__h uint64
	_, _ = v383, v383__h
	var v386, v386__h uint64
	_, _ = v386, v386__h
	var v390 int32
	_ = v390
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v431 int32
	_ = v431
	var v434, v434__h uint64
	_, _ = v434, v434__h
	var v437, v437__h uint64
	_, _ = v437, v437__h
	var v440, v440__h uint64
	_, _ = v440, v440__h
	var v443, v443__h uint64
	_, _ = v443, v443__h
	var v446, v446__h uint64
	_, _ = v446, v446__h
	var v450 int32
	_ = v450
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v491 int32
	_ = v491
	var v494, v494__h uint64
	_, _ = v494, v494__h
	var v497, v497__h uint64
	_, _ = v497, v497__h
	var v500, v500__h uint64
	_, _ = v500, v500__h
	var v503, v503__h uint64
	_, _ = v503, v503__h
	var v506, v506__h uint64
	_, _ = v506, v506__h
	var v510 int32
	_ = v510
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v549, v549__h uint64
	_, _ = v549, v549__h
	var v552 int32
	_ = v552
	var v559 int32
	_ = v559
	var v563 int32
	_ = v563
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v7 = int32(0)
	base.MemoryFill(m, l0, v7, int32(568))
	if l1 == v7 {
		v92 = v7
		goto L5
	} else {
		goto L6
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v92
	if l1 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L5:
	;
	goto L4
L6:
	;
	v17 = F_strcmp(m, l1, int32(8813334))
	mBase = m.M
	if v17 == int32(0) {
		v90 = int32(18526736)
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v92 = v91
	goto L5
L8:
	;
	v23 = F_strcmp(m, l1, int32(8819077))
	mBase = m.M
	if v23 == int32(0) {
		v90 = int32(18526748)
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v29 = F_strcmp(m, l1, int32(8800273))
	mBase = m.M
	if v29 == int32(0) {
		v90 = int32(18526760)
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v35 = F_strcmp(m, l1, int32(8814951))
	mBase = m.M
	if v35 == int32(0) {
		v90 = int32(18526772)
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v41 = F_strcmp(m, l1, int32(8812339))
	mBase = m.M
	if v41 == int32(0) {
		v90 = int32(18526784)
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v47 = F_strcmp(m, l1, int32(8814540))
	mBase = m.M
	if v47 == int32(0) {
		v90 = int32(18526796)
		goto L7
	} else {
		goto L13
	}
L13:
	;
	v53 = F_strcmp(m, l1, int32(8817854))
	mBase = m.M
	if v53 == int32(0) {
		v90 = int32(18526808)
		goto L7
	} else {
		goto L14
	}
L14:
	;
	v59 = F_strcmp(m, l1, int32(8814979))
	mBase = m.M
	if v59 == int32(0) {
		v90 = int32(18526820)
		goto L7
	} else {
		goto L15
	}
L15:
	;
	v65 = F_strcmp(m, l1, int32(8812438))
	mBase = m.M
	if v65 == int32(0) {
		v90 = int32(18526832)
		goto L7
	} else {
		goto L16
	}
L16:
	;
	v71 = F_strcmp(m, l1, int32(8814970))
	mBase = m.M
	if v71 == int32(0) {
		v90 = int32(18526844)
		goto L7
	} else {
		goto L17
	}
L17:
	;
	v77 = F_strcmp(m, l1, int32(8812429))
	mBase = m.M
	if v77 == int32(0) {
		v90 = int32(18526856)
		goto L7
	} else {
		goto L18
	}
L18:
	;
	v83 = F_strcmp(m, l1, int32(8814559))
	mBase = m.M
	if v83 == int32(0) {
		v90 = int32(18526868)
		goto L7
	} else {
		goto L19
	}
L19:
	;
	v87 = F_strcmp(m, l1, int32(8817875))
	mBase = m.M
	if v87 != 0 {
		v92 = v7
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v90 = int32(18526880)
	goto L7
L21:
	;
	base.MemoryFill(m, l0, int32(0), int32(424))
	return int32(1)
L22:
	;
	goto L23
L23:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8800273, 0, 1))))
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v105 == int32(0) {
		v128 = v104
		v129 = v105
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812339, 0, 1))))
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v181 == int32(0) {
		v204 = v180
		v205 = v181
		goto L50
	} else {
		goto L51
	}
L25:
	;
	if v129-v128 != 0 {
		goto L33
	} else {
		goto L34
	}
L26:
	;
	goto L25
L27:
	;
	if v104 != v105 {
		v128 = v104
		v129 = v105
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v113 = l1 + int32(1)
	v114 = int32(8800274)
	goto L29
L29:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	if v118 == int32(0) {
		v128 = v117
		v129 = v118
		goto L26
	} else {
		goto L31
	}
L30:
	;
	v128 = v117
	v129 = v118
	goto L26
L31:
	;
	v121 = int32(1)
	if v117 == v118 {
		v113 = v113 + v121
		v114 = v114 + v121
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8819077, 0, 1))))
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v135 == int32(0) {
		v158 = v134
		v159 = v135
		goto L37
	} else {
		goto L38
	}
L34:
	;
	goto L35
L35:
	;
	if l0 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L36:
	;
	if v159-v158 != 0 {
		goto L24
	} else {
		goto L44
	}
L37:
	;
	goto L36
L38:
	;
	if v134 != v135 {
		v158 = v134
		v159 = v135
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v143 = l1 + int32(1)
	v144 = int32(8819078)
	goto L40
L40:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))))
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))))
	if v148 == int32(0) {
		v158 = v147
		v159 = v148
		goto L37
	} else {
		goto L42
	}
L41:
	;
	v158 = v147
	v159 = v148
	goto L37
L42:
	;
	v151 = int32(1)
	if v147 == v148 {
		v143 = v143 + v151
		v144 = v144 + v151
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	goto L35
L45:
	;
	return base.B2i32(v173 == int32(0))
L46:
	;
	v173 = int32(-173)
	goto L45
L47:
	;
	goto L48
L48:
	;
	v164, v164__h = 0xefcdab8967452301, 0x1032547698badcfe
	v165 = int32(76)
	base.Simd_p_v128_store(m, l0, v165, v164, v164__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 8))) = int64(3285377520)
	v169 = int32(0)
	base.MemoryFill(m, l0, v169, v165)
	v173 = v169
	goto L45
L49:
	;
	if v205-v204 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L50:
	;
	goto L49
L51:
	;
	if v180 != v181 {
		v204 = v180
		v205 = v181
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v189 = l1 + int32(1)
	v190 = int32(8812340)
	goto L53
L53:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
	if v194 == int32(0) {
		v204 = v193
		v205 = v194
		goto L50
	} else {
		goto L55
	}
L54:
	;
	v204 = v193
	v205 = v194
	goto L50
L55:
	;
	v197 = int32(1)
	if v193 == v194 {
		v189 = v189 + v197
		v190 = v190 + v197
		goto L53
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	if l0 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	goto L59
L59:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814951, 0, 1))))
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v230 == int32(0) {
		v253 = v229
		v254 = v230
		goto L65
	} else {
		goto L66
	}
L60:
	;
	return base.B2i32(v222 == int32(0))
L61:
	;
	v222 = int32(-173)
	goto L60
L62:
	;
	goto L63
L63:
	;
	v212, v212__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
	base.Simd_p_v128_store(m, l0, int32(16), v212, v212__h)
	v215, v215__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
	v216 = int32(0)
	base.Simd_p_v128_store(m, l0, v216, v215, v215__h)
	v218, v218__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(96), v218, v218__h)
	v222 = v216
	goto L60
L64:
	;
	if v254-v253 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L65:
	;
	goto L64
L66:
	;
	if v229 != v230 {
		v253 = v229
		v254 = v230
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v238 = l1 + int32(1)
	v239 = int32(8814952)
	goto L68
L68:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))))
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))))
	if v243 == int32(0) {
		v253 = v242
		v254 = v243
		goto L65
	} else {
		goto L70
	}
L69:
	;
	v253 = v242
	v254 = v243
	goto L65
L70:
	;
	v246 = int32(1)
	if v242 == v243 {
		v238 = v238 + v246
		v239 = v239 + v246
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	if l0 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L73:
	;
	goto L74
L74:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814540, 0, 1))))
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v279 == int32(0) {
		v302 = v278
		v303 = v279
		goto L80
	} else {
		goto L81
	}
L75:
	;
	return base.B2i32(v271 == int32(0))
L76:
	;
	v271 = int32(-173)
	goto L75
L77:
	;
	goto L78
L78:
	;
	v261, v261__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
	base.Simd_p_v128_store(m, l0, int32(16), v261, v261__h)
	v264, v264__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
	v265 = int32(0)
	base.Simd_p_v128_store(m, l0, v265, v264, v264__h)
	v267, v267__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(96), v267, v267__h)
	v271 = v265
	goto L75
L79:
	;
	if v303-v302 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L80:
	;
	goto L79
L81:
	;
	if v278 != v279 {
		v302 = v278
		v303 = v279
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v287 = l1 + int32(1)
	v288 = int32(8814541)
	goto L83
L83:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 1))))
	if v292 == int32(0) {
		v302 = v291
		v303 = v292
		goto L80
	} else {
		goto L85
	}
L84:
	;
	v302 = v291
	v303 = v292
	goto L80
L85:
	;
	v295 = int32(1)
	if v291 == v292 {
		v287 = v287 + v295
		v288 = v288 + v295
		goto L83
	} else {
		goto L86
	}
L86:
	;
	goto L84
L87:
	;
	if l0 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L88:
	;
	goto L89
L89:
	;
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814979, 0, 1))))
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v338 == int32(0) {
		v361 = v337
		v362 = v338
		goto L95
	} else {
		goto L96
	}
L90:
	;
	return base.B2i32(v330 == int32(0))
L91:
	;
	v330 = int32(-173)
	goto L90
L92:
	;
	goto L93
L93:
	;
	v310, v310__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
	base.Simd_p_v128_store(m, l0, int32(48), v310, v310__h)
	v313, v313__h = 0x67332667ffc00b31, 0x8eb44a8768581511
	base.Simd_p_v128_store(m, l0, int32(32), v313, v313__h)
	v316, v316__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
	base.Simd_p_v128_store(m, l0, int32(16), v316, v316__h)
	v319, v319__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
	v320 = int32(0)
	base.Simd_p_v128_store(m, l0, v320, v319, v319__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v320
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = v320
	v326, v326__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(200), v326, v326__h)
	v330 = v320
	goto L90
L94:
	;
	if v362-v361 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L95:
	;
	goto L94
L96:
	;
	if v337 != v338 {
		v361 = v337
		v362 = v338
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v346 = l1 + int32(1)
	v347 = int32(8814980)
	goto L98
L98:
	;
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 1))))
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 1))))
	if v351 == int32(0) {
		v361 = v350
		v362 = v351
		goto L95
	} else {
		goto L100
	}
L99:
	;
	v361 = v350
	v362 = v351
	goto L95
L100:
	;
	v354 = int32(1)
	if v350 == v351 {
		v346 = v346 + v354
		v347 = v347 + v354
		goto L98
	} else {
		goto L101
	}
L101:
	;
	goto L99
L102:
	;
	if l0 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L103:
	;
	goto L104
L104:
	;
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812438, 0, 1))))
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v398 == int32(0) {
		v421 = v397
		v422 = v398
		goto L110
	} else {
		goto L111
	}
L105:
	;
	return base.B2i32(v390 == int32(0))
L106:
	;
	v390 = int32(-173)
	goto L105
L107:
	;
	goto L108
L108:
	;
	v371 = int32(0)
	base.MemoryFill(m, l0-int32(-64), v371, int32(160))
	v374, v374__h = 0x3f9d85a86a1d36c8, 0x1112e6ad91d692a1
	base.Simd_p_v128_store(m, l0, int32(48), v374, v374__h)
	v377, v377__h = 0xf6d2b697bd44da8, 0x77e36f7304c48942
	base.Simd_p_v128_store(m, l0, int32(32), v377, v377__h)
	v380, v380__h = 0x1dfab7ae32ff9c82, 0x679dd514582f9fcf
	base.Simd_p_v128_store(m, l0, int32(16), v380, v380__h)
	v383, v383__h = 0x8c3d37c819544da2, 0x73e1996689dcd4d6
	base.Simd_p_v128_store(m, l0, v371, v383, v383__h)
	v386, v386__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(200), v386, v386__h)
	v390 = v371
	goto L105
L109:
	;
	if v422-v421 == int32(0) {
		goto L117
	} else {
		goto L118
	}
L110:
	;
	goto L109
L111:
	;
	if v397 != v398 {
		v421 = v397
		v422 = v398
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v406 = l1 + int32(1)
	v407 = int32(8812439)
	goto L113
L113:
	;
	v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))))
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))))
	if v411 == int32(0) {
		v421 = v410
		v422 = v411
		goto L110
	} else {
		goto L115
	}
L114:
	;
	v421 = v410
	v422 = v411
	goto L110
L115:
	;
	v414 = int32(1)
	if v410 == v411 {
		v406 = v406 + v414
		v407 = v407 + v414
		goto L113
	} else {
		goto L116
	}
L116:
	;
	goto L114
L117:
	;
	if l0 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L118:
	;
	goto L119
L119:
	;
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817854, 0, 1))))
	v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v458 == int32(0) {
		v481 = v457
		v482 = v458
		goto L125
	} else {
		goto L126
	}
L120:
	;
	return base.B2i32(v450 == int32(0))
L121:
	;
	v450 = int32(-173)
	goto L120
L122:
	;
	goto L123
L123:
	;
	v431 = int32(0)
	base.MemoryFill(m, l0-int32(-64), v431, int32(160))
	v434, v434__h = 0x2b0199fc2c85b8aa, 0xeb72ddc81c52ca2
	base.Simd_p_v128_store(m, l0, int32(48), v434, v434__h)
	v437, v437__h = 0x96283ee2a88effe3, 0xbe5e1e2553863992
	base.Simd_p_v128_store(m, l0, int32(32), v437, v437__h)
	v440, v440__h = 0x2393b86b6f53b151, 0x963877195940eabd
	base.Simd_p_v128_store(m, l0, int32(16), v440, v440__h)
	v443, v443__h = 0x22312194fc2bf72c, 0x9f555fa3c84c64c2
	base.Simd_p_v128_store(m, l0, v431, v443, v443__h)
	v446, v446__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(200), v446, v446__h)
	v450 = v431
	goto L120
L124:
	;
	if v482-v481 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L125:
	;
	goto L124
L126:
	;
	if v457 != v458 {
		v481 = v457
		v482 = v458
		goto L125
	} else {
		goto L127
	}
L127:
	;
	v466 = l1 + int32(1)
	v467 = int32(8817855)
	goto L128
L128:
	;
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 1))))
	v471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 1))))
	if v471 == int32(0) {
		v481 = v470
		v482 = v471
		goto L125
	} else {
		goto L130
	}
L129:
	;
	v481 = v470
	v482 = v471
	goto L125
L130:
	;
	v474 = int32(1)
	if v470 == v471 {
		v466 = v466 + v474
		v467 = v467 + v474
		goto L128
	} else {
		goto L131
	}
L131:
	;
	goto L129
L132:
	;
	if l0 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L133:
	;
	goto L134
L134:
	;
	v517 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813334, 0, 1))))
	v518 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v518 == int32(0) {
		v541 = v517
		v542 = v518
		goto L140
	} else {
		goto L141
	}
L135:
	;
	return base.B2i32(v510 == int32(0))
L136:
	;
	v510 = int32(-173)
	goto L135
L137:
	;
	goto L138
L138:
	;
	v491 = int32(0)
	base.MemoryFill(m, l0-int32(-64), v491, int32(160))
	v494, v494__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
	base.Simd_p_v128_store(m, l0, int32(48), v494, v494__h)
	v497, v497__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
	base.Simd_p_v128_store(m, l0, int32(32), v497, v497__h)
	v500, v500__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
	base.Simd_p_v128_store(m, l0, int32(16), v500, v500__h)
	v503, v503__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
	base.Simd_p_v128_store(m, l0, v491, v503, v503__h)
	v506, v506__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(200), v506, v506__h)
	v510 = v491
	goto L135
L139:
	;
	if v542-v541 == int32(0) {
		goto L147
	} else {
		goto L148
	}
L140:
	;
	goto L139
L141:
	;
	if v517 != v518 {
		v541 = v517
		v542 = v518
		goto L140
	} else {
		goto L142
	}
L142:
	;
	v526 = l1 + int32(1)
	v527 = int32(8813335)
	goto L143
L143:
	;
	v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 1))))
	v531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 1))))
	if v531 == int32(0) {
		v541 = v530
		v542 = v531
		goto L140
	} else {
		goto L145
	}
L144:
	;
	v541 = v530
	v542 = v531
	goto L140
L145:
	;
	v534 = int32(1)
	if v530 == v531 {
		v526 = v526 + v534
		v527 = v527 + v534
		goto L143
	} else {
		goto L146
	}
L146:
	;
	goto L144
L147:
	;
	if l0 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L148:
	;
	goto L149
L149:
	;
	v563 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v563
	return v563
L150:
	;
	return base.B2i32(v559 == int32(0))
L151:
	;
	v559 = int32(-173)
	goto L150
L152:
	;
	goto L153
L153:
	;
	v549, v549__h = 0xefcdab8967452301, 0x1032547698badcfe
	base.Simd_p_v128_store(m, l0, int32(76), v549, v549__h)
	v552 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v552
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v552
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	v559 = v552
	goto L150
}
func F_wolfSSL_EVP_DigestVerifyFinal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v78, v78__h uint64
	_, _ = v78, v78__h
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(96)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4))) = l1
	if l0 == v4 {
		v268 = v4
		m.G0 = v11 + int32(96)
		return v268
	} else {
		if l1 == int32(0) {
			v268 = v4
			m.G0 = v11 + int32(96)
			return v268
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
			if v18 != 0 {
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
				v23 = (v19 - int32(3)) & int32(255)
				if base.Ui32(v23) <= base.Ui32(int32(5)) {
					v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(15930312))), 0, 1))))
					v29 = v28
				} else {
					v29 = v4
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v29
				if base.Ui32(v29) < base.Ui32(l2) {
					v268 = v4
					m.G0 = v11 + int32(96)
					return v268
				} else {
					v38 = F_wolfssl_evp_digest_pk_final(m, l0, v11+int32(16), v11+int32(12))
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						if v38 <= int32(0) {
							v268 = v4
							m.G0 = v11 + int32(96)
							return v268
						} else {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
							if v44 != 0 {
								if int32(0) < l2 {
									v47 = int32(0)
									if base.Ui32(int32(4)) <= base.Ui32(l2) {
										v54 = l2 & int32(2147483644)
										v55 = v11 + int32(16)
										v58 = l1
										v59 = v54
										v62, v62__h = 0x0, 0x0
										for {
											v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
											v69, v69__h = base.Simd_p_fx235(m, v63^v64, v62, v62__h)
											v70 = int32(4)
											v75 = v59 - v70
											if v75 != 0 {
												v55 = v55 + v70
												v58 = v58 + v70
												v59 = v75
												v62, v62__h = v69, v69__h
												continue
											} else {
												break
											}
											break
										}
										v78, v78__h = base.Simd_p_fx236(m, v69, v69__h)
										__sv1, __sv1__h = base.Simd_p_fx222(m, v78, v78__h)
										v83 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
										if l2 == v54 {
											v120 = v83
										} else {
											v89 = v83
											v91 = v54
											v98 = l1 + v91
											v99 = l2 - v91
											v101 = v11 + int32(16) + v91
											v102 = v89
											for {
												v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
												v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
												v109 = v102 | (v106 ^ v107)
												v110 = int32(1)
												v115 = v99 - v110
												if v115 != 0 {
													v98 = v98 + v110
													v99 = v115
													v101 = v101 + v110
													v102 = v109
													continue
												} else {
													break
												}
												break
											}
											v120 = v109
										}
									} else {
										v89 = v47
										v91 = v47
										v98 = l1 + v91
										v99 = l2 - v91
										v101 = v11 + int32(16) + v91
										v102 = v89
										for {
											v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
											v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
											v109 = v102 | (v106 ^ v107)
											v110 = int32(1)
											v115 = v99 - v110
											if v115 != 0 {
												v98 = v98 + v110
												v99 = v115
												v101 = v101 + v110
												v102 = v109
												continue
											} else {
												break
											}
											break
										}
										v120 = v109
									}
									if v120 != 0 {
										v268 = int32(0)
									} else {
										v268 = int32(1)
									}
								} else {
									v268 = int32(1)
								}
								m.G0 = v11 + int32(96)
								return v268
							} else {
								v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4)))
								switch v136 - int32(16) {
								case 0:
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
									v141 = v139 - int32(3)
									if base.Ui32(int32(14)) < base.Ui32(v141) {
										v268 = v4
										m.G0 = v11 + int32(96)
										return v268
									} else {
										if int32(base.Ui32(int32(26559))>>(uint(v141)%32))&int32(1) == int32(0) {
											v268 = v4
											m.G0 = v11 + int32(96)
											return v268
										} else {
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141<<(uint(int32(2))%32)+int32(18535900))), 0, 4)))
											v155 = int32(0)
											if v154 == v155 {
												v237 = v155
											} else {
												v162 = F_strcmp(m, v154, int32(8813334))
												mBase = m.M
												if v162 == int32(0) {
													v235 = int32(18526736)
													v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
													v237 = v236
												} else {
													v168 = F_strcmp(m, v154, int32(8819077))
													mBase = m.M
													if v168 == int32(0) {
														v235 = int32(18526748)
														v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
														v237 = v236
													} else {
														v174 = F_strcmp(m, v154, int32(8800273))
														mBase = m.M
														if v174 == int32(0) {
															v235 = int32(18526760)
															v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
															v237 = v236
														} else {
															v180 = F_strcmp(m, v154, int32(8814951))
															mBase = m.M
															if v180 == int32(0) {
																v235 = int32(18526772)
																v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																v237 = v236
															} else {
																v186 = F_strcmp(m, v154, int32(8812339))
																mBase = m.M
																if v186 == int32(0) {
																	v235 = int32(18526784)
																	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																	v237 = v236
																} else {
																	v192 = F_strcmp(m, v154, int32(8814540))
																	mBase = m.M
																	if v192 == int32(0) {
																		v235 = int32(18526796)
																		v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																		v237 = v236
																	} else {
																		v198 = F_strcmp(m, v154, int32(8817854))
																		mBase = m.M
																		if v198 == int32(0) {
																			v235 = int32(18526808)
																			v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																			v237 = v236
																		} else {
																			v204 = F_strcmp(m, v154, int32(8814979))
																			mBase = m.M
																			if v204 == int32(0) {
																				v235 = int32(18526820)
																				v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																				v237 = v236
																			} else {
																				v210 = F_strcmp(m, v154, int32(8812438))
																				mBase = m.M
																				if v210 == int32(0) {
																					v235 = int32(18526832)
																					v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																					v237 = v236
																				} else {
																					v216 = F_strcmp(m, v154, int32(8814970))
																					mBase = m.M
																					if v216 == int32(0) {
																						v235 = int32(18526844)
																						v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																						v237 = v236
																					} else {
																						v222 = F_strcmp(m, v154, int32(8812429))
																						mBase = m.M
																						if v222 == int32(0) {
																							v235 = int32(18526856)
																							v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																							v237 = v236
																						} else {
																							v228 = F_strcmp(m, v154, int32(8814559))
																							mBase = m.M
																							if v228 == int32(0) {
																								v235 = int32(18526868)
																								v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																								v237 = v236
																							} else {
																								v232 = F_strcmp(m, v154, int32(8817875))
																								mBase = m.M
																								if v232 != 0 {
																									v237 = v155
																								} else {
																									v235 = int32(18526880)
																									v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																									v237 = v236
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
												}
											}
											if v237 < int32(0) {
												v268 = v4
												m.G0 = v11 + int32(96)
												return v268
											} else {
												v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
												v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 24, 4)))
												v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 12, 4)))
												v246 = F_wolfSSL_RSA_verify_mgf(m, v237, v11+int32(16), v242, l1, l2, v243, v244, v237, int32(-1))
												mBase = m.M
												v247 = m.ExcPending
												if v247 != 0 {
													return int32(0)
												} else {
													v268 = v246
													m.G0 = v11 + int32(96)
													return v268
												}
											}
										}
									}
								default:
									v268 = v4
									m.G0 = v11 + int32(96)
									return v268
								case 2:
									v251 = F_wolfSSL_d2i_ECDSA_SIG(m, int32(0), v11+int32(92), l2)
									mBase = m.M
									v252 = m.ExcPending
									if v252 != 0 {
										return int32(0)
									} else {
										if v251 == int32(0) {
											v268 = v4
											m.G0 = v11 + int32(96)
											return v268
										} else {
											v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
											v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
											v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
											v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 28, 4)))
											v261 = F_wolfSSL_ECDSA_do_verify(m, v11+int32(16), v257, v251, v260)
											mBase = m.M
											v262 = m.ExcPending
											if v262 != 0 {
												return int32(0)
											} else {
												F_wolfSSL_ECDSA_SIG_free(m, v251)
												mBase = m.M
												v264 = m.ExcPending
												if v264 != 0 {
													return int32(0)
												} else {
													v268 = v261
													m.G0 = v11 + int32(96)
													return v268
												}
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v38 = F_wolfssl_evp_digest_pk_final(m, l0, v11+int32(16), v11+int32(12))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					if v38 <= int32(0) {
						v268 = v4
						m.G0 = v11 + int32(96)
						return v268
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
						if v44 != 0 {
							if int32(0) < l2 {
								v47 = int32(0)
								if base.Ui32(int32(4)) <= base.Ui32(l2) {
									v54 = l2 & int32(2147483644)
									v55 = v11 + int32(16)
									v58 = l1
									v59 = v54
									v62, v62__h = 0x0, 0x0
									for {
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
										v69, v69__h = base.Simd_p_fx235(m, v63^v64, v62, v62__h)
										v70 = int32(4)
										v75 = v59 - v70
										if v75 != 0 {
											v55 = v55 + v70
											v58 = v58 + v70
											v59 = v75
											v62, v62__h = v69, v69__h
											continue
										} else {
											break
										}
										break
									}
									v78, v78__h = base.Simd_p_fx236(m, v69, v69__h)
									__sv2, __sv2__h = base.Simd_p_fx222(m, v78, v78__h)
									v83 = base.Simd_p_i32x4_extract_lane(__sv2, __sv2__h, int32(0))
									if l2 == v54 {
										v120 = v83
									} else {
										v89 = v83
										v91 = v54
										v98 = l1 + v91
										v99 = l2 - v91
										v101 = v11 + int32(16) + v91
										v102 = v89
										for {
											v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
											v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
											v109 = v102 | (v106 ^ v107)
											v110 = int32(1)
											v115 = v99 - v110
											if v115 != 0 {
												v98 = v98 + v110
												v99 = v115
												v101 = v101 + v110
												v102 = v109
												continue
											} else {
												break
											}
											break
										}
										v120 = v109
									}
								} else {
									v89 = v47
									v91 = v47
									v98 = l1 + v91
									v99 = l2 - v91
									v101 = v11 + int32(16) + v91
									v102 = v89
									for {
										v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
										v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
										v109 = v102 | (v106 ^ v107)
										v110 = int32(1)
										v115 = v99 - v110
										if v115 != 0 {
											v98 = v98 + v110
											v99 = v115
											v101 = v101 + v110
											v102 = v109
											continue
										} else {
											break
										}
										break
									}
									v120 = v109
								}
								if v120 != 0 {
									v268 = int32(0)
								} else {
									v268 = int32(1)
								}
							} else {
								v268 = int32(1)
							}
							m.G0 = v11 + int32(96)
							return v268
						} else {
							v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4)))
							switch v136 - int32(16) {
							case 0:
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
								v141 = v139 - int32(3)
								if base.Ui32(int32(14)) < base.Ui32(v141) {
									v268 = v4
									m.G0 = v11 + int32(96)
									return v268
								} else {
									if int32(base.Ui32(int32(26559))>>(uint(v141)%32))&int32(1) == int32(0) {
										v268 = v4
										m.G0 = v11 + int32(96)
										return v268
									} else {
										v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141<<(uint(int32(2))%32)+int32(18535900))), 0, 4)))
										v155 = int32(0)
										if v154 == v155 {
											v237 = v155
										} else {
											v162 = F_strcmp(m, v154, int32(8813334))
											mBase = m.M
											if v162 == int32(0) {
												v235 = int32(18526736)
												v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
												v237 = v236
											} else {
												v168 = F_strcmp(m, v154, int32(8819077))
												mBase = m.M
												if v168 == int32(0) {
													v235 = int32(18526748)
													v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
													v237 = v236
												} else {
													v174 = F_strcmp(m, v154, int32(8800273))
													mBase = m.M
													if v174 == int32(0) {
														v235 = int32(18526760)
														v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
														v237 = v236
													} else {
														v180 = F_strcmp(m, v154, int32(8814951))
														mBase = m.M
														if v180 == int32(0) {
															v235 = int32(18526772)
															v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
															v237 = v236
														} else {
															v186 = F_strcmp(m, v154, int32(8812339))
															mBase = m.M
															if v186 == int32(0) {
																v235 = int32(18526784)
																v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																v237 = v236
															} else {
																v192 = F_strcmp(m, v154, int32(8814540))
																mBase = m.M
																if v192 == int32(0) {
																	v235 = int32(18526796)
																	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																	v237 = v236
																} else {
																	v198 = F_strcmp(m, v154, int32(8817854))
																	mBase = m.M
																	if v198 == int32(0) {
																		v235 = int32(18526808)
																		v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																		v237 = v236
																	} else {
																		v204 = F_strcmp(m, v154, int32(8814979))
																		mBase = m.M
																		if v204 == int32(0) {
																			v235 = int32(18526820)
																			v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																			v237 = v236
																		} else {
																			v210 = F_strcmp(m, v154, int32(8812438))
																			mBase = m.M
																			if v210 == int32(0) {
																				v235 = int32(18526832)
																				v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																				v237 = v236
																			} else {
																				v216 = F_strcmp(m, v154, int32(8814970))
																				mBase = m.M
																				if v216 == int32(0) {
																					v235 = int32(18526844)
																					v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																					v237 = v236
																				} else {
																					v222 = F_strcmp(m, v154, int32(8812429))
																					mBase = m.M
																					if v222 == int32(0) {
																						v235 = int32(18526856)
																						v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																						v237 = v236
																					} else {
																						v228 = F_strcmp(m, v154, int32(8814559))
																						mBase = m.M
																						if v228 == int32(0) {
																							v235 = int32(18526868)
																							v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																							v237 = v236
																						} else {
																							v232 = F_strcmp(m, v154, int32(8817875))
																							mBase = m.M
																							if v232 != 0 {
																								v237 = v155
																							} else {
																								v235 = int32(18526880)
																								v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
																								v237 = v236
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
											}
										}
										if v237 < int32(0) {
											v268 = v4
											m.G0 = v11 + int32(96)
											return v268
										} else {
											v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
											v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 24, 4)))
											v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 12, 4)))
											v246 = F_wolfSSL_RSA_verify_mgf(m, v237, v11+int32(16), v242, l1, l2, v243, v244, v237, int32(-1))
											mBase = m.M
											v247 = m.ExcPending
											if v247 != 0 {
												return int32(0)
											} else {
												v268 = v246
												m.G0 = v11 + int32(96)
												return v268
											}
										}
									}
								}
							default:
								v268 = v4
								m.G0 = v11 + int32(96)
								return v268
							case 2:
								v251 = F_wolfSSL_d2i_ECDSA_SIG(m, int32(0), v11+int32(92), l2)
								mBase = m.M
								v252 = m.ExcPending
								if v252 != 0 {
									return int32(0)
								} else {
									if v251 == int32(0) {
										v268 = v4
										m.G0 = v11 + int32(96)
										return v268
									} else {
										v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
										v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
										v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
										v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 28, 4)))
										v261 = F_wolfSSL_ECDSA_do_verify(m, v11+int32(16), v257, v251, v260)
										mBase = m.M
										v262 = m.ExcPending
										if v262 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_ECDSA_SIG_free(m, v251)
											mBase = m.M
											v264 = m.ExcPending
											if v264 != 0 {
												return int32(0)
											} else {
												v268 = v261
												m.G0 = v11 + int32(96)
												return v268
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
func F_wolfSSL_EVP_MD_CTX_block_size(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	v2 = int32(0)
	if l0 == v2 {
		v57 = v2
		if v57 == int32(0) {
			v95 = int32(0)
		} else {
			v62 = int32(64)
			v64 = F_strcmp(m, v57, int32(8800273))
			mBase = m.M
			if v64 == int32(0) {
				v93 = v62
				v95 = v93
			} else {
				v68 = F_strcmp(m, v57, int32(8819077))
				mBase = m.M
				if v68 == int32(0) {
					v93 = v62
					v95 = v93
				} else {
					v72 = F_strcmp(m, v57, int32(8812339))
					mBase = m.M
					if v72 == int32(0) {
						v93 = v62
						v95 = v93
					} else {
						v76 = F_strcmp(m, v57, int32(8813334))
						mBase = m.M
						if v76 == int32(0) {
							v93 = v62
							v95 = v93
						} else {
							v80 = F_strcmp(m, v57, int32(8814951))
							mBase = m.M
							if v80 == int32(0) {
								v93 = v62
								v95 = v93
							} else {
								v84 = F_strcmp(m, v57, int32(8814540))
								mBase = m.M
								if v84 == int32(0) {
									v95 = int32(128)
								} else {
									v91 = F_strcmp(m, v57, int32(8817854))
									mBase = m.M
									if v91 != 0 {
										v92 = int32(0)
									} else {
										v92 = int32(128)
									}
									v93 = v92
									v95 = v93
								}
							}
						}
					}
				}
			}
		}
		return v95
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
		if v5 != 0 {
			v6 = int32(8796631)
			v11 = int32(64)
			v13 = F_strcmp(m, v6, int32(8800273))
			mBase = m.M
			if v13 == int32(0) {
				v42 = v11
				v44 = v42
			} else {
				v17 = F_strcmp(m, v6, int32(8819077))
				mBase = m.M
				if v17 == int32(0) {
					v42 = v11
					v44 = v42
				} else {
					v21 = F_strcmp(m, v6, int32(8812339))
					mBase = m.M
					if v21 == int32(0) {
						v42 = v11
						v44 = v42
					} else {
						v25 = F_strcmp(m, v6, int32(8813334))
						mBase = m.M
						if v25 == int32(0) {
							v42 = v11
							v44 = v42
						} else {
							v29 = F_strcmp(m, v6, int32(8814951))
							mBase = m.M
							if v29 == int32(0) {
								v42 = v11
								v44 = v42
							} else {
								v33 = F_strcmp(m, v6, int32(8814540))
								mBase = m.M
								if v33 == int32(0) {
									v44 = int32(128)
								} else {
									v40 = F_strcmp(m, v6, int32(8817854))
									mBase = m.M
									if v40 != 0 {
										v41 = int32(0)
									} else {
										v41 = int32(128)
									}
									v42 = v41
									v44 = v42
								}
							}
						}
					}
				}
			}
			return v44
		} else {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
			v48 = v46 - int32(3)
			if base.Ui32(int32(14)) < base.Ui32(v48) {
				v57 = v2
			} else {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48<<(uint(int32(2))%32)+int32(18536424))), 0, 4)))
				v57 = v55
			}
			if v57 == int32(0) {
				v95 = int32(0)
			} else {
				v62 = int32(64)
				v64 = F_strcmp(m, v57, int32(8800273))
				mBase = m.M
				if v64 == int32(0) {
					v93 = v62
					v95 = v93
				} else {
					v68 = F_strcmp(m, v57, int32(8819077))
					mBase = m.M
					if v68 == int32(0) {
						v93 = v62
						v95 = v93
					} else {
						v72 = F_strcmp(m, v57, int32(8812339))
						mBase = m.M
						if v72 == int32(0) {
							v93 = v62
							v95 = v93
						} else {
							v76 = F_strcmp(m, v57, int32(8813334))
							mBase = m.M
							if v76 == int32(0) {
								v93 = v62
								v95 = v93
							} else {
								v80 = F_strcmp(m, v57, int32(8814951))
								mBase = m.M
								if v80 == int32(0) {
									v93 = v62
									v95 = v93
								} else {
									v84 = F_strcmp(m, v57, int32(8814540))
									mBase = m.M
									if v84 == int32(0) {
										v95 = int32(128)
									} else {
										v91 = F_strcmp(m, v57, int32(8817854))
										mBase = m.M
										if v91 != 0 {
											v92 = int32(0)
										} else {
											v92 = int32(128)
										}
										v93 = v92
										v95 = v93
									}
								}
							}
						}
					}
				}
			}
			return v95
		}
	}
}
func F_wolfSSL_EVP_MD_CTX_copy_ex(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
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
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82, v82__h uint64
	_, _ = v82, v82__h
	var v85 int32
	_ = v85
	var v86, v86__h uint64
	_, _ = v86, v86__h
	var v89 int32
	_ = v89
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v93 int32
	_ = v93
	var v94, v94__h uint64
	_, _ = v94, v94__h
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	v3 = int32(0)
	if l0 == v3 {
		v348 = v3
		return v348
	} else {
		if l1 == int32(0) {
			v348 = v3
			return v348
		} else {
			v10 = F_wolfSSL_EVP_MD_CTX_cleanup(m, l0)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				base.MemoryCopy(m, l0, l1, int32(568))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 556, 4)))
				if v16 != 0 {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
					if v17 == int32(0) {
						v353 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v353
						return v353
					} else {
						v21 = F_wolfSSL_Malloc(m, int32(36))
						mBase = m.M
						v22 = m.ExcPending
						if v22 != 0 {
							return int32(0)
						} else {
							if v21 == int32(0) {
								v353 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v353
								return v353
							} else {
								v25, v25__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v21, int32(4), v25, v25__h)
								base.Simd_p_v128_store(m, v21, int32(20), v25, v25__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v17
								v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
								if v32 == int32(0) {
								} else {
									v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
									if v35 == int32(0) {
									} else {
										v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4))) = v38
									}
								}
								v45 = base.AtomicRmwAdd32(m, v17+int32(16), int32(0), int32(1))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v21
								base.MemoryFill(m, l0, int32(0), int32(552))
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 560, 4)))
								if v53 != 0 {
									v54 = int32(0)
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 544, 4)))
									v58 = F_wc_HmacInit(m, l0, v56, v54)
									mBase = m.M
									if v58 != 0 {
										v103 = v54
									} else {
										v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
										switch v59 - int32(3) {
										case 0:
											v62 = F_wc_Md5Copy(m, l1, l0)
											mBase = m.M
											v68 = v62
											if v68 != 0 {
												v103 = v54
											} else {
												v69 = int32(224)
												v73 = int32(128)
												base.MemoryCopy(m, l0+v69, l1+v69, v73)
												v75 = int32(352)
												base.MemoryCopy(m, l0+v75, l1+v75, v73)
												v81 = int32(528)
												v85 = int32(512)
												v89 = int32(496)
												v93 = int32(480)
												v82, v82__h, v86, v86__h, v90, v90__h, v94, v94__h = base.Simd_p_fx19(m, l1, v81, l0, v85, v89, v93)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v56
												v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v98)
												v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v100)
												v103 = int32(1)
											}
										case 1:
											v63 = F_wc_ShaCopy(m, l1, l0)
											mBase = m.M
											v68 = v63
											if v68 != 0 {
												v103 = v54
											} else {
												v69 = int32(224)
												v73 = int32(128)
												base.MemoryCopy(m, l0+v69, l1+v69, v73)
												v75 = int32(352)
												base.MemoryCopy(m, l0+v75, l1+v75, v73)
												v81 = int32(528)
												v85 = int32(512)
												v89 = int32(496)
												v93 = int32(480)
												v82, v82__h, v86, v86__h, v90, v90__h, v94, v94__h = base.Simd_p_fx19(m, l1, v81, l0, v85, v89, v93)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v56
												v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v98)
												v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v100)
												v103 = int32(1)
											}
										case 2:
											v64 = F_wc_Sha224Copy(m, l1, l0)
											mBase = m.M
											v68 = v64
											if v68 != 0 {
												v103 = v54
											} else {
												v69 = int32(224)
												v73 = int32(128)
												base.MemoryCopy(m, l0+v69, l1+v69, v73)
												v75 = int32(352)
												base.MemoryCopy(m, l0+v75, l1+v75, v73)
												v81 = int32(528)
												v85 = int32(512)
												v89 = int32(496)
												v93 = int32(480)
												v82, v82__h, v86, v86__h, v90, v90__h, v94, v94__h = base.Simd_p_fx19(m, l1, v81, l0, v85, v89, v93)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v56
												v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v98)
												v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v100)
												v103 = int32(1)
											}
										case 3:
											v65 = F_wc_Sha224Copy(m, l1, l0)
											mBase = m.M
											v68 = v65
											if v68 != 0 {
												v103 = v54
											} else {
												v69 = int32(224)
												v73 = int32(128)
												base.MemoryCopy(m, l0+v69, l1+v69, v73)
												v75 = int32(352)
												base.MemoryCopy(m, l0+v75, l1+v75, v73)
												v81 = int32(528)
												v85 = int32(512)
												v89 = int32(496)
												v93 = int32(480)
												v82, v82__h, v86, v86__h, v90, v90__h, v94, v94__h = base.Simd_p_fx19(m, l1, v81, l0, v85, v89, v93)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v56
												v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v98)
												v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v100)
												v103 = int32(1)
											}
										case 4:
											v66 = F_wc_Sha512Copy(m, l1, l0)
											mBase = m.M
											v68 = v66
											if v68 != 0 {
												v103 = v54
											} else {
												v69 = int32(224)
												v73 = int32(128)
												base.MemoryCopy(m, l0+v69, l1+v69, v73)
												v75 = int32(352)
												base.MemoryCopy(m, l0+v75, l1+v75, v73)
												v81 = int32(528)
												v85 = int32(512)
												v89 = int32(496)
												v93 = int32(480)
												v82, v82__h, v86, v86__h, v90, v90__h, v94, v94__h = base.Simd_p_fx19(m, l1, v81, l0, v85, v89, v93)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v56
												v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v98)
												v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v100)
												v103 = int32(1)
											}
										case 5:
											v67 = F_wc_Sha512Copy(m, l1, l0)
											mBase = m.M
											v68 = v67
											if v68 != 0 {
												v103 = v54
											} else {
												v69 = int32(224)
												v73 = int32(128)
												base.MemoryCopy(m, l0+v69, l1+v69, v73)
												v75 = int32(352)
												base.MemoryCopy(m, l0+v75, l1+v75, v73)
												v81 = int32(528)
												v85 = int32(512)
												v89 = int32(496)
												v93 = int32(480)
												v82, v82__h, v86, v86__h, v90, v90__h, v94, v94__h = base.Simd_p_fx19(m, l1, v81, l0, v85, v89, v93)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v56
												v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v98)
												v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v100)
												v103 = int32(1)
											}
										default:
											v103 = v54
										}
									}
									return v103
								} else {
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4)))
									switch v106 - int32(3) {
									case 0:
										v110 = int32(-173)
										if l1 == int32(0) {
											v118 = v110
										} else {
											if l0 == int32(0) {
												v118 = v110
											} else {
												base.MemoryCopy(m, l0, l1, int32(96))
												v118 = int32(0)
											}
										}
										v345 = v118
									case 1:
										v120 = int32(-173)
										if l1 == int32(0) {
											v128 = v120
										} else {
											if l0 == int32(0) {
												v128 = v120
											} else {
												base.MemoryCopy(m, l0, l1, int32(100))
												v128 = int32(0)
											}
										}
										v345 = v128
									case 2:
										v131 = int32(-173)
										if l1 == int32(0) {
											v163 = v131
										} else {
											if l0 == int32(0) {
												v163 = v131
											} else {
												v136 = base.AtomicFence(m)
												v138 = l0 & int32(3)
												if v138 == int32(0) {
													base.MemoryFill(m, l0, int32(0), int32(112))
												} else {
													v145 = int32(4) - v138
													if v145 != 0 {
														base.MemoryFill(m, l0, int32(0), v145)
													} else {
													}
													v148 = l0 + v145
													v149 = int32(0)
													base.MemoryFill(m, v148, v149, int32(108))
													if v138 == v149 {
													} else {
														base.MemoryFill(m, v148+int32(108), int32(0), v138)
													}
												}
												v159 = base.AtomicFence(m)
												base.MemoryCopy(m, l0, l1, int32(112))
												v163 = int32(0)
											}
										}
										v345 = v163
									case 3:
										v167 = int32(-173)
										if l1 == int32(0) {
											v199 = v167
										} else {
											if l0 == int32(0) {
												v199 = v167
											} else {
												v172 = base.AtomicFence(m)
												v174 = l0 & int32(3)
												if v174 == int32(0) {
													base.MemoryFill(m, l0, int32(0), int32(112))
												} else {
													v181 = int32(4) - v174
													if v181 != 0 {
														base.MemoryFill(m, l0, int32(0), v181)
													} else {
													}
													v184 = l0 + v181
													v185 = int32(0)
													base.MemoryFill(m, v184, v185, int32(108))
													if v174 == v185 {
													} else {
														base.MemoryFill(m, v184+int32(108), int32(0), v174)
													}
												}
												v195 = base.AtomicFence(m)
												base.MemoryCopy(m, l0, l1, int32(112))
												v199 = int32(0)
											}
										}
										v345 = v199
									case 4:
										v203 = int32(-173)
										if l1 == int32(0) {
											v235 = v203
										} else {
											if l0 == int32(0) {
												v235 = v203
											} else {
												v208 = base.AtomicFence(m)
												v210 = l0 & int32(3)
												if v210 == int32(0) {
													base.MemoryFill(m, l0, int32(0), int32(224))
												} else {
													v217 = int32(4) - v210
													if v217 != 0 {
														base.MemoryFill(m, l0, int32(0), v217)
													} else {
													}
													v220 = l0 + v217
													v221 = int32(0)
													base.MemoryFill(m, v220, v221, int32(220))
													if v210 == v221 {
													} else {
														base.MemoryFill(m, v220+int32(220), int32(0), v210)
													}
												}
												v231 = base.AtomicFence(m)
												base.MemoryCopy(m, l0, l1, int32(224))
												v235 = int32(0)
											}
										}
										v345 = v235
									case 5:
										v239 = int32(-173)
										if l1 == int32(0) {
											v271 = v239
										} else {
											if l0 == int32(0) {
												v271 = v239
											} else {
												v244 = base.AtomicFence(m)
												v246 = l0 & int32(3)
												if v246 == int32(0) {
													base.MemoryFill(m, l0, int32(0), int32(224))
												} else {
													v253 = int32(4) - v246
													if v253 != 0 {
														base.MemoryFill(m, l0, int32(0), v253)
													} else {
													}
													v256 = l0 + v253
													v257 = int32(0)
													base.MemoryFill(m, v256, v257, int32(220))
													if v246 == v257 {
													} else {
														base.MemoryFill(m, v256+int32(220), int32(0), v246)
													}
												}
												v267 = base.AtomicFence(m)
												base.MemoryCopy(m, l0, l1, int32(224))
												v271 = int32(0)
											}
										}
										v345 = v271
									default:
										v345 = int32(-173)
									case 13:
										v275 = int32(-173)
										if l1 == int32(0) {
											v307 = v275
										} else {
											if l0 == int32(0) {
												v307 = v275
											} else {
												v280 = base.AtomicFence(m)
												v282 = l0 & int32(3)
												if v282 == int32(0) {
													base.MemoryFill(m, l0, int32(0), int32(224))
												} else {
													v289 = int32(4) - v282
													if v289 != 0 {
														base.MemoryFill(m, l0, int32(0), v289)
													} else {
													}
													v292 = l0 + v289
													v293 = int32(0)
													base.MemoryFill(m, v292, v293, int32(220))
													if v282 == v293 {
													} else {
														base.MemoryFill(m, v292+int32(220), int32(0), v282)
													}
												}
												v303 = base.AtomicFence(m)
												base.MemoryCopy(m, l0, l1, int32(224))
												v307 = int32(0)
											}
										}
										v345 = v307
									case 14:
										v311 = int32(-173)
										if l1 == int32(0) {
											v343 = v311
										} else {
											if l0 == int32(0) {
												v343 = v311
											} else {
												v316 = base.AtomicFence(m)
												v318 = l0 & int32(3)
												if v318 == int32(0) {
													base.MemoryFill(m, l0, int32(0), int32(224))
												} else {
													v325 = int32(4) - v318
													if v325 != 0 {
														base.MemoryFill(m, l0, int32(0), v325)
													} else {
													}
													v328 = l0 + v325
													v329 = int32(0)
													base.MemoryFill(m, v328, v329, int32(220))
													if v318 == v329 {
													} else {
														base.MemoryFill(m, v328+int32(220), int32(0), v318)
													}
												}
												v339 = base.AtomicFence(m)
												base.MemoryCopy(m, l0, l1, int32(224))
												v343 = int32(0)
											}
										}
										v345 = v343
									}
									v348 = base.B2i32(v345 == int32(0))
									return v348
								}
							}
						}
					}
				} else {
					base.MemoryFill(m, l0, int32(0), int32(552))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 560, 4)))
					if v53 != 0 {
						v54 = int32(0)
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 544, 4)))
						v58 = F_wc_HmacInit(m, l0, v56, v54)
						mBase = m.M
						if v58 != 0 {
							v103 = v54
						} else {
							v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
							switch v59 - int32(3) {
							case 0:
								v62 = F_wc_Md5Copy(m, l1, l0)
								mBase = m.M
								v68 = v62
								if v68 != 0 {
									v103 = v54
								} else {
									v69 = int32(224)
									v73 = int32(128)
									base.MemoryCopy(m, l0+v69, l1+v69, v73)
									v75 = int32(352)
									base.MemoryCopy(m, l0+v75, l1+v75, v73)
									v81 = int32(528)
									v85 = int32(512)
									v89 = int32(496)
									v93 = int32(480)
									v82, v82__h, v86, v86__h, v90, v90__h, v94, v94__h = base.Simd_p_fx19(m, l1, v81, l0, v85, v89, v93)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v56
									v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v98)
									v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v100)
									v103 = int32(1)
								}
							case 1:
								v63 = F_wc_ShaCopy(m, l1, l0)
								mBase = m.M
								v68 = v63
								if v68 != 0 {
									v103 = v54
								} else {
									v69 = int32(224)
									v73 = int32(128)
									base.MemoryCopy(m, l0+v69, l1+v69, v73)
									v75 = int32(352)
									base.MemoryCopy(m, l0+v75, l1+v75, v73)
									v81 = int32(528)
									v85 = int32(512)
									v89 = int32(496)
									v93 = int32(480)
									v82, v82__h, v86, v86__h, v90, v90__h, v94, v94__h = base.Simd_p_fx19(m, l1, v81, l0, v85, v89, v93)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v56
									v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v98)
									v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v100)
									v103 = int32(1)
								}
							case 2:
								v64 = F_wc_Sha224Copy(m, l1, l0)
								mBase = m.M
								v68 = v64
								if v68 != 0 {
									v103 = v54
								} else {
									v69 = int32(224)
									v73 = int32(128)
									base.MemoryCopy(m, l0+v69, l1+v69, v73)
									v75 = int32(352)
									base.MemoryCopy(m, l0+v75, l1+v75, v73)
									v81 = int32(528)
									v85 = int32(512)
									v89 = int32(496)
									v93 = int32(480)
									v82, v82__h, v86, v86__h, v90, v90__h, v94, v94__h = base.Simd_p_fx19(m, l1, v81, l0, v85, v89, v93)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v56
									v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v98)
									v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v100)
									v103 = int32(1)
								}
							case 3:
								v65 = F_wc_Sha224Copy(m, l1, l0)
								mBase = m.M
								v68 = v65
								if v68 != 0 {
									v103 = v54
								} else {
									v69 = int32(224)
									v73 = int32(128)
									base.MemoryCopy(m, l0+v69, l1+v69, v73)
									v75 = int32(352)
									base.MemoryCopy(m, l0+v75, l1+v75, v73)
									v81 = int32(528)
									v85 = int32(512)
									v89 = int32(496)
									v93 = int32(480)
									v82, v82__h, v86, v86__h, v90, v90__h, v94, v94__h = base.Simd_p_fx19(m, l1, v81, l0, v85, v89, v93)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v56
									v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v98)
									v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v100)
									v103 = int32(1)
								}
							case 4:
								v66 = F_wc_Sha512Copy(m, l1, l0)
								mBase = m.M
								v68 = v66
								if v68 != 0 {
									v103 = v54
								} else {
									v69 = int32(224)
									v73 = int32(128)
									base.MemoryCopy(m, l0+v69, l1+v69, v73)
									v75 = int32(352)
									base.MemoryCopy(m, l0+v75, l1+v75, v73)
									v81 = int32(528)
									v85 = int32(512)
									v89 = int32(496)
									v93 = int32(480)
									v82, v82__h, v86, v86__h, v90, v90__h, v94, v94__h = base.Simd_p_fx19(m, l1, v81, l0, v85, v89, v93)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v56
									v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v98)
									v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v100)
									v103 = int32(1)
								}
							case 5:
								v67 = F_wc_Sha512Copy(m, l1, l0)
								mBase = m.M
								v68 = v67
								if v68 != 0 {
									v103 = v54
								} else {
									v69 = int32(224)
									v73 = int32(128)
									base.MemoryCopy(m, l0+v69, l1+v69, v73)
									v75 = int32(352)
									base.MemoryCopy(m, l0+v75, l1+v75, v73)
									v81 = int32(528)
									v85 = int32(512)
									v89 = int32(496)
									v93 = int32(480)
									v82, v82__h, v86, v86__h, v90, v90__h, v94, v94__h = base.Simd_p_fx19(m, l1, v81, l0, v85, v89, v93)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v56
									v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v98)
									v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v100)
									v103 = int32(1)
								}
							default:
								v103 = v54
							}
						}
						return v103
					} else {
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4)))
						switch v106 - int32(3) {
						case 0:
							v110 = int32(-173)
							if l1 == int32(0) {
								v118 = v110
							} else {
								if l0 == int32(0) {
									v118 = v110
								} else {
									base.MemoryCopy(m, l0, l1, int32(96))
									v118 = int32(0)
								}
							}
							v345 = v118
						case 1:
							v120 = int32(-173)
							if l1 == int32(0) {
								v128 = v120
							} else {
								if l0 == int32(0) {
									v128 = v120
								} else {
									base.MemoryCopy(m, l0, l1, int32(100))
									v128 = int32(0)
								}
							}
							v345 = v128
						case 2:
							v131 = int32(-173)
							if l1 == int32(0) {
								v163 = v131
							} else {
								if l0 == int32(0) {
									v163 = v131
								} else {
									v136 = base.AtomicFence(m)
									v138 = l0 & int32(3)
									if v138 == int32(0) {
										base.MemoryFill(m, l0, int32(0), int32(112))
									} else {
										v145 = int32(4) - v138
										if v145 != 0 {
											base.MemoryFill(m, l0, int32(0), v145)
										} else {
										}
										v148 = l0 + v145
										v149 = int32(0)
										base.MemoryFill(m, v148, v149, int32(108))
										if v138 == v149 {
										} else {
											base.MemoryFill(m, v148+int32(108), int32(0), v138)
										}
									}
									v159 = base.AtomicFence(m)
									base.MemoryCopy(m, l0, l1, int32(112))
									v163 = int32(0)
								}
							}
							v345 = v163
						case 3:
							v167 = int32(-173)
							if l1 == int32(0) {
								v199 = v167
							} else {
								if l0 == int32(0) {
									v199 = v167
								} else {
									v172 = base.AtomicFence(m)
									v174 = l0 & int32(3)
									if v174 == int32(0) {
										base.MemoryFill(m, l0, int32(0), int32(112))
									} else {
										v181 = int32(4) - v174
										if v181 != 0 {
											base.MemoryFill(m, l0, int32(0), v181)
										} else {
										}
										v184 = l0 + v181
										v185 = int32(0)
										base.MemoryFill(m, v184, v185, int32(108))
										if v174 == v185 {
										} else {
											base.MemoryFill(m, v184+int32(108), int32(0), v174)
										}
									}
									v195 = base.AtomicFence(m)
									base.MemoryCopy(m, l0, l1, int32(112))
									v199 = int32(0)
								}
							}
							v345 = v199
						case 4:
							v203 = int32(-173)
							if l1 == int32(0) {
								v235 = v203
							} else {
								if l0 == int32(0) {
									v235 = v203
								} else {
									v208 = base.AtomicFence(m)
									v210 = l0 & int32(3)
									if v210 == int32(0) {
										base.MemoryFill(m, l0, int32(0), int32(224))
									} else {
										v217 = int32(4) - v210
										if v217 != 0 {
											base.MemoryFill(m, l0, int32(0), v217)
										} else {
										}
										v220 = l0 + v217
										v221 = int32(0)
										base.MemoryFill(m, v220, v221, int32(220))
										if v210 == v221 {
										} else {
											base.MemoryFill(m, v220+int32(220), int32(0), v210)
										}
									}
									v231 = base.AtomicFence(m)
									base.MemoryCopy(m, l0, l1, int32(224))
									v235 = int32(0)
								}
							}
							v345 = v235
						case 5:
							v239 = int32(-173)
							if l1 == int32(0) {
								v271 = v239
							} else {
								if l0 == int32(0) {
									v271 = v239
								} else {
									v244 = base.AtomicFence(m)
									v246 = l0 & int32(3)
									if v246 == int32(0) {
										base.MemoryFill(m, l0, int32(0), int32(224))
									} else {
										v253 = int32(4) - v246
										if v253 != 0 {
											base.MemoryFill(m, l0, int32(0), v253)
										} else {
										}
										v256 = l0 + v253
										v257 = int32(0)
										base.MemoryFill(m, v256, v257, int32(220))
										if v246 == v257 {
										} else {
											base.MemoryFill(m, v256+int32(220), int32(0), v246)
										}
									}
									v267 = base.AtomicFence(m)
									base.MemoryCopy(m, l0, l1, int32(224))
									v271 = int32(0)
								}
							}
							v345 = v271
						default:
							v345 = int32(-173)
						case 13:
							v275 = int32(-173)
							if l1 == int32(0) {
								v307 = v275
							} else {
								if l0 == int32(0) {
									v307 = v275
								} else {
									v280 = base.AtomicFence(m)
									v282 = l0 & int32(3)
									if v282 == int32(0) {
										base.MemoryFill(m, l0, int32(0), int32(224))
									} else {
										v289 = int32(4) - v282
										if v289 != 0 {
											base.MemoryFill(m, l0, int32(0), v289)
										} else {
										}
										v292 = l0 + v289
										v293 = int32(0)
										base.MemoryFill(m, v292, v293, int32(220))
										if v282 == v293 {
										} else {
											base.MemoryFill(m, v292+int32(220), int32(0), v282)
										}
									}
									v303 = base.AtomicFence(m)
									base.MemoryCopy(m, l0, l1, int32(224))
									v307 = int32(0)
								}
							}
							v345 = v307
						case 14:
							v311 = int32(-173)
							if l1 == int32(0) {
								v343 = v311
							} else {
								if l0 == int32(0) {
									v343 = v311
								} else {
									v316 = base.AtomicFence(m)
									v318 = l0 & int32(3)
									if v318 == int32(0) {
										base.MemoryFill(m, l0, int32(0), int32(224))
									} else {
										v325 = int32(4) - v318
										if v325 != 0 {
											base.MemoryFill(m, l0, int32(0), v325)
										} else {
										}
										v328 = l0 + v325
										v329 = int32(0)
										base.MemoryFill(m, v328, v329, int32(220))
										if v318 == v329 {
										} else {
											base.MemoryFill(m, v328+int32(220), int32(0), v318)
										}
									}
									v339 = base.AtomicFence(m)
									base.MemoryCopy(m, l0, l1, int32(224))
									v343 = int32(0)
								}
							}
							v345 = v343
						}
						v348 = base.B2i32(v345 == int32(0))
						return v348
					}
				}
			}
		}
	}
}
func F_wolfSSL_EVP_MD_type(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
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
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	v2 = int32(0)
	if l0 == v2 {
		v448 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v448
L2:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813334, 0, 1))))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v12 == int32(0) {
		v35 = v11
		v36 = v12
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 4, 4)))
	v448 = v447
	goto L1
L4:
	;
	if v36-v35 == int32(0) {
		v446 = int32(18526736)
		goto L3
	} else {
		goto L12
	}
L5:
	;
	goto L4
L6:
	;
	if v11 != v12 {
		v35 = v11
		v36 = v12
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v20 = l0 + int32(1)
	v21 = int32(8813335)
	goto L8
L8:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v25 == int32(0) {
		v35 = v24
		v36 = v25
		goto L5
	} else {
		goto L10
	}
L9:
	;
	v35 = v24
	v36 = v25
	goto L5
L10:
	;
	v28 = int32(1)
	if v24 == v25 {
		v20 = v20 + v28
		v21 = v21 + v28
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8819077, 0, 1))))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v46 == int32(0) {
		v69 = v45
		v70 = v46
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v70-v69 == int32(0) {
		v446 = int32(18526748)
		goto L3
	} else {
		goto L21
	}
L14:
	;
	goto L13
L15:
	;
	if v45 != v46 {
		v69 = v45
		v70 = v46
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v54 = l0 + int32(1)
	v55 = int32(8819078)
	goto L17
L17:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	if v59 == int32(0) {
		v69 = v58
		v70 = v59
		goto L14
	} else {
		goto L19
	}
L18:
	;
	v69 = v58
	v70 = v59
	goto L14
L19:
	;
	v62 = int32(1)
	if v58 == v59 {
		v54 = v54 + v62
		v55 = v55 + v62
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8800273, 0, 1))))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v80 == int32(0) {
		v103 = v79
		v104 = v80
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v104-v103 == int32(0) {
		v446 = int32(18526760)
		goto L3
	} else {
		goto L30
	}
L23:
	;
	goto L22
L24:
	;
	if v79 != v80 {
		v103 = v79
		v104 = v80
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v88 = l0 + int32(1)
	v89 = int32(8800274)
	goto L26
L26:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	if v93 == int32(0) {
		v103 = v92
		v104 = v93
		goto L23
	} else {
		goto L28
	}
L27:
	;
	v103 = v92
	v104 = v93
	goto L23
L28:
	;
	v96 = int32(1)
	if v92 == v93 {
		v88 = v88 + v96
		v89 = v89 + v96
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814951, 0, 1))))
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v114 == int32(0) {
		v137 = v113
		v138 = v114
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v138-v137 == int32(0) {
		v446 = int32(18526772)
		goto L3
	} else {
		goto L39
	}
L32:
	;
	goto L31
L33:
	;
	if v113 != v114 {
		v137 = v113
		v138 = v114
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v122 = l0 + int32(1)
	v123 = int32(8814952)
	goto L35
L35:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	if v127 == int32(0) {
		v137 = v126
		v138 = v127
		goto L32
	} else {
		goto L37
	}
L36:
	;
	v137 = v126
	v138 = v127
	goto L32
L37:
	;
	v130 = int32(1)
	if v126 == v127 {
		v122 = v122 + v130
		v123 = v123 + v130
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812339, 0, 1))))
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v148 == int32(0) {
		v171 = v147
		v172 = v148
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v172-v171 == int32(0) {
		v446 = int32(18526784)
		goto L3
	} else {
		goto L48
	}
L41:
	;
	goto L40
L42:
	;
	if v147 != v148 {
		v171 = v147
		v172 = v148
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v156 = l0 + int32(1)
	v157 = int32(8812340)
	goto L44
L44:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))))
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))))
	if v161 == int32(0) {
		v171 = v160
		v172 = v161
		goto L41
	} else {
		goto L46
	}
L45:
	;
	v171 = v160
	v172 = v161
	goto L41
L46:
	;
	v164 = int32(1)
	if v160 == v161 {
		v156 = v156 + v164
		v157 = v157 + v164
		goto L44
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814540, 0, 1))))
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v182 == int32(0) {
		v205 = v181
		v206 = v182
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if v206-v205 == int32(0) {
		v446 = int32(18526796)
		goto L3
	} else {
		goto L57
	}
L50:
	;
	goto L49
L51:
	;
	if v181 != v182 {
		v205 = v181
		v206 = v182
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v190 = l0 + int32(1)
	v191 = int32(8814541)
	goto L53
L53:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
	if v195 == int32(0) {
		v205 = v194
		v206 = v195
		goto L50
	} else {
		goto L55
	}
L54:
	;
	v205 = v194
	v206 = v195
	goto L50
L55:
	;
	v198 = int32(1)
	if v194 == v195 {
		v190 = v190 + v198
		v191 = v191 + v198
		goto L53
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817854, 0, 1))))
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v216 == int32(0) {
		v239 = v215
		v240 = v216
		goto L59
	} else {
		goto L60
	}
L58:
	;
	if v240-v239 == int32(0) {
		v446 = int32(18526808)
		goto L3
	} else {
		goto L66
	}
L59:
	;
	goto L58
L60:
	;
	if v215 != v216 {
		v239 = v215
		v240 = v216
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v224 = l0 + int32(1)
	v225 = int32(8817855)
	goto L62
L62:
	;
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
	if v229 == int32(0) {
		v239 = v228
		v240 = v229
		goto L59
	} else {
		goto L64
	}
L63:
	;
	v239 = v228
	v240 = v229
	goto L59
L64:
	;
	v232 = int32(1)
	if v228 == v229 {
		v224 = v224 + v232
		v225 = v225 + v232
		goto L62
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814979, 0, 1))))
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v250 == int32(0) {
		v273 = v249
		v274 = v250
		goto L68
	} else {
		goto L69
	}
L67:
	;
	if v274-v273 == int32(0) {
		v446 = int32(18526820)
		goto L3
	} else {
		goto L75
	}
L68:
	;
	goto L67
L69:
	;
	if v249 != v250 {
		v273 = v249
		v274 = v250
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v258 = l0 + int32(1)
	v259 = int32(8814980)
	goto L71
L71:
	;
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))))
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))))
	if v263 == int32(0) {
		v273 = v262
		v274 = v263
		goto L68
	} else {
		goto L73
	}
L72:
	;
	v273 = v262
	v274 = v263
	goto L68
L73:
	;
	v266 = int32(1)
	if v262 == v263 {
		v258 = v258 + v266
		v259 = v259 + v266
		goto L71
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812438, 0, 1))))
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v284 == int32(0) {
		v307 = v283
		v308 = v284
		goto L77
	} else {
		goto L78
	}
L76:
	;
	if v308-v307 == int32(0) {
		v446 = int32(18526832)
		goto L3
	} else {
		goto L84
	}
L77:
	;
	goto L76
L78:
	;
	if v283 != v284 {
		v307 = v283
		v308 = v284
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v292 = l0 + int32(1)
	v293 = int32(8812439)
	goto L80
L80:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 1))))
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))))
	if v297 == int32(0) {
		v307 = v296
		v308 = v297
		goto L77
	} else {
		goto L82
	}
L81:
	;
	v307 = v296
	v308 = v297
	goto L77
L82:
	;
	v300 = int32(1)
	if v296 == v297 {
		v292 = v292 + v300
		v293 = v293 + v300
		goto L80
	} else {
		goto L83
	}
L83:
	;
	goto L81
L84:
	;
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814970, 0, 1))))
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v318 == int32(0) {
		v341 = v317
		v342 = v318
		goto L86
	} else {
		goto L87
	}
L85:
	;
	if v342-v341 == int32(0) {
		v446 = int32(18526844)
		goto L3
	} else {
		goto L93
	}
L86:
	;
	goto L85
L87:
	;
	if v317 != v318 {
		v341 = v317
		v342 = v318
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v326 = l0 + int32(1)
	v327 = int32(8814971)
	goto L89
L89:
	;
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))))
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	if v331 == int32(0) {
		v341 = v330
		v342 = v331
		goto L86
	} else {
		goto L91
	}
L90:
	;
	v341 = v330
	v342 = v331
	goto L86
L91:
	;
	v334 = int32(1)
	if v330 == v331 {
		v326 = v326 + v334
		v327 = v327 + v334
		goto L89
	} else {
		goto L92
	}
L92:
	;
	goto L90
L93:
	;
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812429, 0, 1))))
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v352 == int32(0) {
		v375 = v351
		v376 = v352
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if v376-v375 == int32(0) {
		v446 = int32(18526856)
		goto L3
	} else {
		goto L102
	}
L95:
	;
	goto L94
L96:
	;
	if v351 != v352 {
		v375 = v351
		v376 = v352
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v360 = l0 + int32(1)
	v361 = int32(8812430)
	goto L98
L98:
	;
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 1))))
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))))
	if v365 == int32(0) {
		v375 = v364
		v376 = v365
		goto L95
	} else {
		goto L100
	}
L99:
	;
	v375 = v364
	v376 = v365
	goto L95
L100:
	;
	v368 = int32(1)
	if v364 == v365 {
		v360 = v360 + v368
		v361 = v361 + v368
		goto L98
	} else {
		goto L101
	}
L101:
	;
	goto L99
L102:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814559, 0, 1))))
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v386 == int32(0) {
		v409 = v385
		v410 = v386
		goto L104
	} else {
		goto L105
	}
L103:
	;
	if v410-v409 == int32(0) {
		v446 = int32(18526868)
		goto L3
	} else {
		goto L111
	}
L104:
	;
	goto L103
L105:
	;
	if v385 != v386 {
		v409 = v385
		v410 = v386
		goto L104
	} else {
		goto L106
	}
L106:
	;
	v394 = l0 + int32(1)
	v395 = int32(8814560)
	goto L107
L107:
	;
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 1))))
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 1))))
	if v399 == int32(0) {
		v409 = v398
		v410 = v399
		goto L104
	} else {
		goto L109
	}
L108:
	;
	v409 = v398
	v410 = v399
	goto L104
L109:
	;
	v402 = int32(1)
	if v398 == v399 {
		v394 = v394 + v402
		v395 = v395 + v402
		goto L107
	} else {
		goto L110
	}
L110:
	;
	goto L108
L111:
	;
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817875, 0, 1))))
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v418 == int32(0) {
		v441 = v417
		v442 = v418
		goto L113
	} else {
		goto L114
	}
L112:
	;
	if v442-v441 != 0 {
		v448 = v2
		goto L1
	} else {
		goto L120
	}
L113:
	;
	goto L112
L114:
	;
	if v417 != v418 {
		v441 = v417
		v442 = v418
		goto L113
	} else {
		goto L115
	}
L115:
	;
	v426 = l0 + int32(1)
	v427 = int32(8817876)
	goto L116
L116:
	;
	v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 1))))
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 1))))
	if v431 == int32(0) {
		v441 = v430
		v442 = v431
		goto L113
	} else {
		goto L118
	}
L117:
	;
	v441 = v430
	v442 = v431
	goto L113
L118:
	;
	v434 = int32(1)
	if v430 == v431 {
		v426 = v426 + v434
		v427 = v427 + v434
		goto L116
	} else {
		goto L119
	}
L119:
	;
	goto L117
L120:
	;
	v446 = int32(18526880)
	goto L3
}
func F_wolfSSL_EVP_PKEY_CTX_add1_hkdf_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	v4 = int32(0)
	if l0 == v4 {
		return int32(0)
	} else {
		if l2 < int32(0) {
			v49 = v4
			return v49
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v13 == int32(0) {
				v49 = v4
				return v49
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
				v18 = base.B2i32(v16 == int32(1036))
				if l1 == int32(0) {
					v49 = v18
					return v49
				} else {
					if l2 == int32(0) {
						v49 = v18
						return v49
					} else {
						if v16 != int32(1036) {
							v49 = v18
							return v49
						} else {
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4)))
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
							v29 = F_wolfSSL_Realloc(m, v26, v27+l2)
							mBase = m.M
							v32 = m.ExcPending
							if v32 != 0 {
								return int32(0)
							} else {
								if v29 == int32(0) {
									v49 = int32(0)
								} else {
									v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 72, 4))) = v29
									if l2 != 0 {
										v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 72, 4)))
										v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 76, 4)))
										base.MemoryCopy(m, v38+v39, l1, l2)
									} else {
									}
									v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 76, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 76, 4))) = v44 + l2
									v49 = int32(1)
								}
								return v49
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_EVP_PKEY_assign_DH(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	v3 = int32(0)
	if l0 == v3 {
		v66 = v3
		return v66
	} else {
		if l1 == int32(0) {
			v66 = v3
			return v66
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			if v10 == int32(0) {
				v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
				v26 = v24 & int32(247)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v26)
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				if v28 == int32(0) {
					v40 = v26
					v42 = v40 & int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v42)
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					if v44 == int32(0) {
						v56 = v42
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
						v60 = int32(1)
						v64 = v56&int32(252) | v60
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
						v66 = v60
						return v66
					} else {
						if v40&int32(2) == int32(0) {
							v56 = v42
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
							v60 = int32(1)
							v64 = v56&int32(252) | v60
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
							v66 = v60
							return v66
						} else {
							F_wolfSSL_EC_KEY_free(m, v44)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
								v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
								v56 = v55
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
								v60 = int32(1)
								v64 = v56&int32(252) | v60
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
								v66 = v60
								return v66
							}
						}
					}
				} else {
					if v24&int32(1) == int32(0) {
						v40 = v26
						v42 = v40 & int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v42)
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						if v44 == int32(0) {
							v56 = v42
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
							v60 = int32(1)
							v64 = v56&int32(252) | v60
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
							v66 = v60
							return v66
						} else {
							if v40&int32(2) == int32(0) {
								v56 = v42
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
								v60 = int32(1)
								v64 = v56&int32(252) | v60
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
								v66 = v60
								return v66
							} else {
								F_wolfSSL_EC_KEY_free(m, v44)
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
									v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
									v56 = v55
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
									v60 = int32(1)
									v64 = v56&int32(252) | v60
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
									v66 = v60
									return v66
								}
							}
						}
					} else {
						F_wolfSSL_DH_free(m, v28)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
							v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
							v40 = v39
							v42 = v40 & int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v42)
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
							if v44 == int32(0) {
								v56 = v42
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
								v60 = int32(1)
								v64 = v56&int32(252) | v60
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
								v66 = v60
								return v66
							} else {
								if v40&int32(2) == int32(0) {
									v56 = v42
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
									v60 = int32(1)
									v64 = v56&int32(252) | v60
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
									v66 = v60
									return v66
								} else {
									F_wolfSSL_EC_KEY_free(m, v44)
									mBase = m.M
									v52 = m.ExcPending
									if v52 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
										v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
										v56 = v55
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
										v60 = int32(1)
										v64 = v56&int32(252) | v60
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
										v66 = v60
										return v66
									}
								}
							}
						}
					}
				}
			} else {
				v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
				if v13&int32(8) == int32(0) {
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
					v26 = v24 & int32(247)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v26)
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					if v28 == int32(0) {
						v40 = v26
						v42 = v40 & int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v42)
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						if v44 == int32(0) {
							v56 = v42
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
							v60 = int32(1)
							v64 = v56&int32(252) | v60
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
							v66 = v60
							return v66
						} else {
							if v40&int32(2) == int32(0) {
								v56 = v42
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
								v60 = int32(1)
								v64 = v56&int32(252) | v60
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
								v66 = v60
								return v66
							} else {
								F_wolfSSL_EC_KEY_free(m, v44)
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
									v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
									v56 = v55
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
									v60 = int32(1)
									v64 = v56&int32(252) | v60
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
									v66 = v60
									return v66
								}
							}
						}
					} else {
						if v24&int32(1) == int32(0) {
							v40 = v26
							v42 = v40 & int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v42)
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
							if v44 == int32(0) {
								v56 = v42
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
								v60 = int32(1)
								v64 = v56&int32(252) | v60
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
								v66 = v60
								return v66
							} else {
								if v40&int32(2) == int32(0) {
									v56 = v42
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
									v60 = int32(1)
									v64 = v56&int32(252) | v60
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
									v66 = v60
									return v66
								} else {
									F_wolfSSL_EC_KEY_free(m, v44)
									mBase = m.M
									v52 = m.ExcPending
									if v52 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
										v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
										v56 = v55
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
										v60 = int32(1)
										v64 = v56&int32(252) | v60
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
										v66 = v60
										return v66
									}
								}
							}
						} else {
							F_wolfSSL_DH_free(m, v28)
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
								v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
								v40 = v39
								v42 = v40 & int32(254)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v42)
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
								if v44 == int32(0) {
									v56 = v42
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
									v60 = int32(1)
									v64 = v56&int32(252) | v60
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
									v66 = v60
									return v66
								} else {
									if v40&int32(2) == int32(0) {
										v56 = v42
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
										v60 = int32(1)
										v64 = v56&int32(252) | v60
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
										v66 = v60
										return v66
									} else {
										F_wolfSSL_EC_KEY_free(m, v44)
										mBase = m.M
										v52 = m.ExcPending
										if v52 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
											v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
											v56 = v55
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
											v60 = int32(1)
											v64 = v56&int32(252) | v60
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
											v66 = v60
											return v66
										}
									}
								}
							}
						}
					}
				} else {
					F_wolfSSL_RSA_free(m, v10)
					mBase = m.M
					v21 = m.ExcPending
					if v21 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
						v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
						v26 = v24 & int32(247)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v26)
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						if v28 == int32(0) {
							v40 = v26
							v42 = v40 & int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v42)
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
							if v44 == int32(0) {
								v56 = v42
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
								v60 = int32(1)
								v64 = v56&int32(252) | v60
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
								v66 = v60
								return v66
							} else {
								if v40&int32(2) == int32(0) {
									v56 = v42
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
									v60 = int32(1)
									v64 = v56&int32(252) | v60
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
									v66 = v60
									return v66
								} else {
									F_wolfSSL_EC_KEY_free(m, v44)
									mBase = m.M
									v52 = m.ExcPending
									if v52 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
										v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
										v56 = v55
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
										v60 = int32(1)
										v64 = v56&int32(252) | v60
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
										v66 = v60
										return v66
									}
								}
							}
						} else {
							if v24&int32(1) == int32(0) {
								v40 = v26
								v42 = v40 & int32(254)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v42)
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
								if v44 == int32(0) {
									v56 = v42
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
									v60 = int32(1)
									v64 = v56&int32(252) | v60
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
									v66 = v60
									return v66
								} else {
									if v40&int32(2) == int32(0) {
										v56 = v42
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
										v60 = int32(1)
										v64 = v56&int32(252) | v60
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
										v66 = v60
										return v66
									} else {
										F_wolfSSL_EC_KEY_free(m, v44)
										mBase = m.M
										v52 = m.ExcPending
										if v52 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
											v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
											v56 = v55
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
											v60 = int32(1)
											v64 = v56&int32(252) | v60
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
											v66 = v60
											return v66
										}
									}
								}
							} else {
								F_wolfSSL_DH_free(m, v28)
								mBase = m.M
								v36 = m.ExcPending
								if v36 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
									v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
									v40 = v39
									v42 = v40 & int32(254)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v42)
									v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
									if v44 == int32(0) {
										v56 = v42
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
										v60 = int32(1)
										v64 = v56&int32(252) | v60
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
										v66 = v60
										return v66
									} else {
										if v40&int32(2) == int32(0) {
											v56 = v42
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
											v60 = int32(1)
											v64 = v56&int32(252) | v60
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
											v66 = v60
											return v66
										} else {
											F_wolfSSL_EC_KEY_free(m, v44)
											mBase = m.M
											v52 = m.ExcPending
											if v52 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
												v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
												v56 = v55
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(28)
												v60 = int32(1)
												v64 = v56&int32(252) | v60
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v64)
												v66 = v60
												return v66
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
func F_wolfSSL_EVP_PKEY_bits(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	v2 = int32(0)
	if l0 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v7 - int32(16) {
	case 0:
		goto L6
	default:
		v149 = v2
		goto L4
	case 2:
		goto L5
	}
L4:
	;
	v150 = int32(0)
	if v150 < v149 {
		goto L75
	} else {
		goto L76
	}
L5:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v133 == int32(0) {
		v149 = v2
		goto L4
	} else {
		goto L69
	}
L6:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v10 == int32(0) {
		v149 = v2
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 1))))
	if v13&int32(1) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	if v10 != 0 {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	goto L10
L10:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	if v127 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L11:
	;
	if v124 != int32(1) {
		v149 = v2
		goto L4
	} else {
		goto L64
	}
L12:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v23 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L13:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	if v20 != 0 {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v124 = int32(-1)
	goto L11
L16:
	;
	goto L15
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16488, 4))) = int32(0)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	if v51 != 0 {
		goto L26
	} else {
		goto L27
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16488, 4))) = int32(0)
	v124 = int32(-1)
	goto L11
L19:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v33 == int32(0) {
		goto L17
	} else {
		goto L23
	}
L20:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if v26 == int32(0) {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	v29 = F_sp_copy(m, v26, v20)
	mBase = m.M
	if v29 == int32(0) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L18
L23:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	if v36 == int32(0) {
		goto L18
	} else {
		goto L24
	}
L24:
	;
	v41 = F_sp_copy(m, v36, v20+int32(2060))
	mBase = m.M
	if v41 == int32(0) {
		goto L17
	} else {
		goto L25
	}
L25:
	;
	goto L18
L26:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	if v52 != 0 {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	goto L28
L28:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if v62 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16488, 4))) = int32(1)
	goto L28
L30:
	;
	v55 = F_sp_copy(m, v52, v20+int32(4120))
	mBase = m.M
	if v55 == int32(0) {
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v124 = int32(-1)
	goto L11
L33:
	;
	goto L32
L34:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	if v73 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L35:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if v65 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v68 = F_sp_copy(m, v65, v20+int32(6180))
	mBase = m.M
	if v68 == int32(0) {
		goto L34
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v124 = int32(-1)
	goto L11
L39:
	;
	goto L38
L40:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	if v84 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L41:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	if v76 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v79 = F_sp_copy(m, v76, v20+int32(8240))
	mBase = m.M
	if v79 == int32(0) {
		goto L40
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v124 = int32(-1)
	goto L11
L45:
	;
	goto L44
L46:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	if v95 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L47:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
	if v87 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v90 = F_sp_copy(m, v87, v20+int32(10300))
	mBase = m.M
	if v90 == int32(0) {
		goto L46
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v124 = int32(-1)
	goto L11
L51:
	;
	goto L50
L52:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
	if v106 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L53:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	if v98 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v101 = F_sp_copy(m, v98, v20+int32(12360))
	mBase = m.M
	if v101 == int32(0) {
		goto L52
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v124 = int32(-1)
	goto L11
L57:
	;
	goto L56
L58:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 1))))
	v118 = int32(1)
	v119 = v117 | v118
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 1))) = uint8(v119)
	v124 = v118
	goto L11
L59:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
	if v109 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v112 = F_sp_copy(m, v109, v20+int32(14420))
	mBase = m.M
	if v112 == int32(0) {
		goto L58
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v124 = int32(-1)
	goto L11
L63:
	;
	goto L62
L64:
	;
	goto L10
L65:
	;
	v149 = v132
	goto L4
L66:
	;
	v132 = int32(-173)
	goto L65
L67:
	;
	goto L68
L68:
	;
	v131 = F_sp_unsigned_bin_size(m, v127)
	mBase = m.M
	v132 = v131
	goto L65
L69:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4)))
	if v136 == int32(0) {
		v149 = v2
		goto L4
	} else {
		goto L70
	}
L70:
	;
	v139 = int32(0)
	if v136 == v139 {
		v147 = v139
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v149 = v147
	goto L4
L72:
	;
	goto L71
L73:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4)))
	if v142 == int32(0) {
		v147 = v139
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v147 = v145
	goto L72
L75:
	;
	v153 = v149
	goto L77
L76:
	;
	v153 = v150
	goto L77
L77:
	;
	return v153 << (uint(int32(3)) % 32)
}
func F_wolfSSL_EVP_PKEY_decrypt_init(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	v2 = int32(0)
	if l0 == v2 {
		v15 = v2
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v6 == int32(0) {
			v15 = v2
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
			if v9 != int32(16) {
				v15 = v2
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(128)
				v15 = int32(1)
			}
		}
	}
	return v15
}
func F_wolfSSL_EVP_PKEY_get1_RSA(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	v2 = int32(0)
	if l0 == v2 {
		v16 = v2
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v6 == int32(0) {
			v16 = v2
		} else {
			v13 = base.AtomicRmwAdd32(m, v6+int32(44), int32(0), int32(1))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v16 = v14
		}
	}
	return v16
}
func F_wolfSSL_EVP_PKEY_get_default_digest_nid(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	v3 = int32(0)
	if l0 == v3 {
		v17 = v3
	} else {
		if l1 == int32(0) {
			v17 = v3
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			switch v8 - int32(16) {
			case 0, 2:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(672)
				v17 = int32(1)
			case 1:
				v17 = v3
			default:
				if v8 != int32(855) {
					v17 = v3
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(672)
					v17 = int32(1)
				}
			}
		}
	}
	return v17
}
func F_wolfSSL_EVP_PKEY_id(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		return v6
	}
}
func F_wolfSSL_EVP_PKEY_is_a(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	v3 = int32(0)
	if l0 == v3 {
		v97 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v97
L2:
	;
	if l1 == int32(0) {
		v97 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8799120, 0, 1))))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v15 == int32(0) {
		v38 = v14
		v39 = v15
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	if v91 == int32(0) {
		v97 = v3
		goto L1
	} else {
		goto L30
	}
L5:
	;
	if v39-v38 == int32(0) {
		v90 = int32(18534528)
		goto L4
	} else {
		goto L13
	}
L6:
	;
	goto L5
L7:
	;
	if v14 != v15 {
		v38 = v14
		v39 = v15
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v23 = l1 + int32(1)
	v24 = int32(8799121)
	goto L9
L9:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if v28 == int32(0) {
		v38 = v27
		v39 = v28
		goto L6
	} else {
		goto L11
	}
L10:
	;
	v38 = v27
	v39 = v28
	goto L6
L11:
	;
	v31 = int32(1)
	if v27 == v28 {
		v23 = v23 + v31
		v24 = v24 + v31
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	switch v43 - int32(68) {
	case 0:
		goto L15
	case 1:
		goto L16
	default:
		goto L14
	}
L14:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8799197, 0, 1))))
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v62 == int32(0) {
		v85 = v61
		v86 = v62
		goto L22
	} else {
		goto L23
	}
L15:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v52 != int32(72) {
		goto L14
	} else {
		goto L19
	}
L16:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v46 != int32(67) {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	if v49 != 0 {
		goto L14
	} else {
		goto L18
	}
L18:
	;
	v90 = int32(18534536)
	goto L4
L19:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	if v55 != 0 {
		goto L14
	} else {
		goto L20
	}
L20:
	;
	v90 = int32(18534544)
	goto L4
L21:
	;
	if v86-v85 != 0 {
		v97 = v3
		goto L1
	} else {
		goto L29
	}
L22:
	;
	goto L21
L23:
	;
	if v61 != v62 {
		v85 = v61
		v86 = v62
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v70 = l1 + int32(1)
	v71 = int32(8799198)
	goto L25
L25:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	if v75 == int32(0) {
		v85 = v74
		v86 = v75
		goto L22
	} else {
		goto L27
	}
L26:
	;
	v85 = v74
	v86 = v75
	goto L22
L27:
	;
	v78 = int32(1)
	if v74 == v75 {
		v70 = v70 + v78
		v71 = v71 + v78
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v90 = int32(18534552)
	goto L4
L30:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v97 = base.B2i32(v94 == v91)
	goto L1
}
func F_wolfSSL_EVP_PKEY_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	v3 = F_wolfSSL_Malloc(m, int32(92))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 == int32(0) {
			return int32(0)
		} else {
			v13 = int32(0)
			base.MemoryFill(m, v3+int32(8), v13, int32(84))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 8))) = int64(68719476736)
			v22 = F_wc_InitRng_ex(m, v3+int32(36), v13, int32(-2))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				if v22 != 0 {
					F_wolfSSL_Free(m, v3)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(16))), 0, 4))) = int32(1)
					return v3
				}
			}
		}
	}
}
func F_wolfSSL_EVP_PKEY_new_mac_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v58 int32
	_ = v58
	v5 = int32(0)
	if l0 != int32(855) {
		v58 = v5
		return v58
	} else {
		if l3 != 0 {
			v9 = l2
		} else {
			v9 = int32(1)
		}
		if v9 == int32(0) {
			v58 = v5
			return v58
		} else {
			v13 = F_wolfSSL_Malloc(m, int32(92))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if v13 == int32(0) {
					v58 = v5
					return v58
				} else {
					v21 = int32(0)
					base.MemoryFill(m, v13+int32(8), v21, int32(84))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = int64(68719476736)
					v30 = F_wc_InitRng_ex(m, v13+int32(36), v21, int32(-2))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						if v30 != 0 {
							F_wolfSSL_Free(m, v13)
							mBase = m.M
							v33 = m.ExcPending
							if v33 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 4))) = int32(1)
							v40 = F_wolfSSL_Malloc(m, l3)
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v40
								if l3 <= int32(0) {
									if l3 == int32(0) {
									} else {
										if l3 == int32(0) {
										} else {
											base.MemoryCopy(m, v40, l2, l3)
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = l3
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 8))) = int64(3672197038935)
									v58 = v13
									return v58
								} else {
									if v40 != 0 {
										if l3 == int32(0) {
										} else {
											if l3 == int32(0) {
											} else {
												base.MemoryCopy(m, v40, l2, l3)
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = l3
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 8))) = int64(3672197038935)
										v58 = v13
										return v58
									} else {
										F_wolfSSL_EVP_PKEY_free(m, v13)
										mBase = m.M
										v46 = m.ExcPending
										if v46 != 0 {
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
func F_wolfSSL_EVP_SignInit_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	if l0 == int32(0) {
		return int32(0)
	} else {
		if l0 == int32(0) {
			v81 = int32(0)
		} else {
			v11 = int32(0)
			base.MemoryFill(m, l0, v11, int32(568))
			v14 = F_EvpMd2MacType(m, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v14
			if l1 == v11 {
				base.MemoryFill(m, l0, int32(0), int32(424))
				v81 = int32(1)
			} else {
				v23 = F_strcmp(m, l1, int32(8800273))
				mBase = m.M
				if v23 != 0 {
					v25 = F_strcmp(m, l1, int32(8819077))
					mBase = m.M
					if v25 != 0 {
						v30 = F_strcmp(m, l1, int32(8812339))
						mBase = m.M
						if v30 == int32(0) {
							v33 = F_wc_InitSha256(m, l0)
							mBase = m.M
							v81 = base.B2i32(v33 == int32(0))
						} else {
							v37 = F_strcmp(m, l1, int32(8814951))
							mBase = m.M
							if v37 == int32(0) {
								v40 = F_wc_InitSha224(m, l0)
								mBase = m.M
								v81 = base.B2i32(v40 == int32(0))
							} else {
								v44 = F_strcmp(m, l1, int32(8814540))
								mBase = m.M
								if v44 == int32(0) {
									v47 = F_wc_InitSha384(m, l0)
									mBase = m.M
									v81 = base.B2i32(v47 == int32(0))
								} else {
									v51 = F_strcmp(m, l1, int32(8814979))
									mBase = m.M
									if v51 == int32(0) {
										v54 = F_wc_InitSha512_2(m, l0)
										mBase = m.M
										v81 = base.B2i32(v54 == int32(0))
									} else {
										v58 = F_strcmp(m, l1, int32(8812438))
										mBase = m.M
										if v58 == int32(0) {
											v61 = F_wc_InitSha512_3(m, l0)
											mBase = m.M
											v81 = base.B2i32(v61 == int32(0))
										} else {
											v65 = F_strcmp(m, l1, int32(8817854))
											mBase = m.M
											if v65 == int32(0) {
												v68 = F_wc_InitSha512_1(m, l0)
												mBase = m.M
												v81 = base.B2i32(v68 == int32(0))
											} else {
												v72 = F_strcmp(m, l1, int32(8813334))
												mBase = m.M
												if v72 == int32(0) {
													v75 = F_wc_InitMd5(m, l0)
													mBase = m.M
													v81 = base.B2i32(v75 == int32(0))
												} else {
													v78 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v78
													v81 = v78
												}
											}
										}
									}
								}
							}
						}
					} else {
						v26 = F_wc_InitSha(m, l0)
						mBase = m.M
						v81 = base.B2i32(v26 == int32(0))
					}
				} else {
					v26 = F_wc_InitSha(m, l0)
					mBase = m.M
					v81 = base.B2i32(v26 == int32(0))
				}
			}
		}
		return v81
	}
}
func F_wolfSSL_EVP_sha512_1(m *base.Module) int32 {
	var v2 int32
	_ = v2
	v2 = F_wolfSSL_EVP_get_digestbyname(m, int32(8817854))
	return v2
}
