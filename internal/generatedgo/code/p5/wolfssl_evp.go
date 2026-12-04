package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_WOLFSSL_EVP_CIPHER_mode(m *base.Module, l0 int32) int32 {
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
		if base.Ui32(int32(22)) < base.Ui32(v100) {
			v107 = v2
		} else {
			v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(15930232))), 0, 1))))
			v107 = v105
		}
	}
	return v107
}
func F_wolfSSL_EVP_BytesToKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	v9 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(144)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v9
	base.MemoryFill(m, v12, v9, int32(140))
	v20 = int32(-173)
	if v12 == v9 {
		v111 = v20
		v113 = v111
	} else {
		if l0 == int32(0) {
			v111 = v20
			v113 = v111
		} else {
			v26 = F_strcmp(m, l0, int32(15941794))
			mBase = m.M
			if v26 == int32(0) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 8))) = int64(34359738376)
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
				if v32 != 0 {
					v111 = int32(0)
					v113 = v111
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(8)
					v113 = int32(0)
				}
			} else {
				v37 = F_strcmp(m, l0, int32(15941802))
				mBase = m.M
				if v37 == int32(0) {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 8))) = int64(103079215111)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
					if v43 != 0 {
						v111 = int32(0)
						v113 = v111
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(8)
						v113 = int32(0)
					}
				} else {
					v48 = F_strcmp(m, l0, int32(15941815))
					mBase = m.M
					if v48 == int32(0) {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 8))) = int64(68719476738)
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
						if v54 != 0 {
							v111 = int32(0)
							v113 = v111
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(16)
							v113 = int32(0)
						}
					} else {
						v59 = F_strcmp(m, l0, int32(15941827))
						mBase = m.M
						if v59 == int32(0) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 8))) = int64(103079215106)
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							if v65 != 0 {
								v111 = int32(0)
								v113 = v111
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(16)
								v113 = int32(0)
							}
						} else {
							v70 = F_strcmp(m, l0, int32(15941839))
							mBase = m.M
							if v70 == int32(0) {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 8))) = int64(137438953474)
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								if v76 != 0 {
									v111 = int32(0)
									v113 = v111
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(16)
									v113 = int32(0)
								}
							} else {
								v81 = F_strcmp(m, l0, int32(15941851))
								mBase = m.M
								if v81 == int32(0) {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 8))) = int64(68719476740)
									v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
									if v87 != 0 {
										v111 = int32(0)
										v113 = v111
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(16)
										v113 = int32(0)
									}
								} else {
									v92 = F_strcmp(m, l0, int32(15941863))
									mBase = m.M
									if v92 == int32(0) {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 8))) = int64(103079215108)
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
										if v98 != 0 {
											v111 = int32(0)
											v113 = v111
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(16)
											v113 = int32(0)
										}
									} else {
										v104 = F_strcmp(m, l0, int32(15941875))
										mBase = m.M
										if v104 != 0 {
											v111 = int32(-174)
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 8))) = int64(137438953476)
											v107 = int32(0)
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
											if v108 != 0 {
												v111 = v107
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(16)
												v111 = v107
											}
										}
										v113 = v111
									}
								}
							}
						}
					}
				}
			}
		}
	}
	if int32(0) <= v113 {
		if l3 == int32(0) {
			v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
			v192 = v118
			if int32(0) <= v192 {
				v197 = v192
			} else {
				v197 = int32(0)
			}
		} else {
			v119 = int32(0)
			v121 = v12 + int32(140)
			v125 = F_strlen(m, l1)
			mBase = m.M
			if base.Ui32(v125) < base.Ui32(int32(3)) {
				v180 = v119
			} else {
				v128 = int32(4)
				v130 = F_strcmp(m, int32(8800273), l1)
				mBase = m.M
				if v130 == int32(0) {
					v170 = v128
					if v121 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v170
					} else {
					}
					v172 = F_wc_HashGetDigestSize(m, v170)
					mBase = m.M
					v180 = int32(base.Ui32(v172^int32(-1)) >> (uint(int32(31)) % 32))
				} else {
					v134 = F_strcmp(m, int32(8819077), l1)
					mBase = m.M
					if v134 == int32(0) {
						v170 = v128
						if v121 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v170
						} else {
						}
						v172 = F_wc_HashGetDigestSize(m, v170)
						mBase = m.M
						v180 = int32(base.Ui32(v172^int32(-1)) >> (uint(int32(31)) % 32))
					} else {
						v138 = F_strcmp(m, int32(8814951), l1)
						mBase = m.M
						if v138 == int32(0) {
							v170 = int32(5)
							if v121 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v170
							} else {
							}
							v172 = F_wc_HashGetDigestSize(m, v170)
							mBase = m.M
							v180 = int32(base.Ui32(v172^int32(-1)) >> (uint(int32(31)) % 32))
						} else {
							v143 = F_strcmp(m, int32(8812339), l1)
							mBase = m.M
							if v143 == int32(0) {
								v170 = int32(6)
								if v121 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v170
								} else {
								}
								v172 = F_wc_HashGetDigestSize(m, v170)
								mBase = m.M
								v180 = int32(base.Ui32(v172^int32(-1)) >> (uint(int32(31)) % 32))
							} else {
								v148 = F_strcmp(m, int32(8814540), l1)
								mBase = m.M
								if v148 == int32(0) {
									v170 = int32(7)
									if v121 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v170
									} else {
									}
									v172 = F_wc_HashGetDigestSize(m, v170)
									mBase = m.M
									v180 = int32(base.Ui32(v172^int32(-1)) >> (uint(int32(31)) % 32))
								} else {
									v153 = F_strcmp(m, int32(8817854), l1)
									mBase = m.M
									if v153 == int32(0) {
										v170 = int32(8)
										if v121 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v170
										} else {
										}
										v172 = F_wc_HashGetDigestSize(m, v170)
										mBase = m.M
										v180 = int32(base.Ui32(v172^int32(-1)) >> (uint(int32(31)) % 32))
									} else {
										v158 = F_strcmp(m, int32(8814979), l1)
										mBase = m.M
										if v158 == int32(0) {
											v170 = int32(16)
											if v121 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v170
											} else {
											}
											v172 = F_wc_HashGetDigestSize(m, v170)
											mBase = m.M
											v180 = int32(base.Ui32(v172^int32(-1)) >> (uint(int32(31)) % 32))
										} else {
											v163 = F_strcmp(m, int32(8812438), l1)
											mBase = m.M
											if v163 == int32(0) {
												v170 = int32(17)
												if v121 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v170
												} else {
												}
												v172 = F_wc_HashGetDigestSize(m, v170)
												mBase = m.M
												v180 = int32(base.Ui32(v172^int32(-1)) >> (uint(int32(31)) % 32))
											} else {
												v168 = F_strcmp(m, int32(8813334), l1)
												mBase = m.M
												if v168 != 0 {
													v180 = v119
												} else {
													v170 = int32(3)
													if v121 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v170
													} else {
													}
													v172 = F_wc_HashGetDigestSize(m, v170)
													mBase = m.M
													v180 = int32(base.Ui32(v172^int32(-1)) >> (uint(int32(31)) % 32))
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
			if v180 == int32(0) {
				v197 = v119
			} else {
				v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
				v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
				v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4)))
				v188 = F_wc_PBKDF1_ex(m, l6, v183, l7, v184, l3, l4, l2, int32(8), l5, v186, int32(0))
				mBase = m.M
				v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
				if v188 != 0 {
					v190 = v188
				} else {
					v190 = v189
				}
				v192 = v190
				if int32(0) <= v192 {
					v197 = v192
				} else {
					v197 = int32(0)
				}
			}
		}
	} else {
		v197 = int32(0)
	}
	m.G0 = v12 + int32(144)
	return v197
}
func F_wolfSSL_EVP_DecryptFinal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v4 = int32(0)
	if l0 == v4 {
		v12 = v4
		return v12
	} else {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
		if v7 != 0 {
			v12 = v4
			return v12
		} else {
			v8 = F_wolfSSL_EVP_CipherFinal(m, l0, l1, l2)
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				return int32(0)
			} else {
				v12 = v8
				return v12
			}
		}
	}
}
func F_wolfSSL_EVP_DigestInit_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	if l0 == int32(0) {
		v77 = int32(0)
	} else {
		v7 = int32(0)
		base.MemoryFill(m, l0, v7, int32(568))
		v10 = F_EvpMd2MacType(m, l1)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v10
		if l1 == v7 {
			base.MemoryFill(m, l0, int32(0), int32(424))
			v77 = int32(1)
		} else {
			v19 = F_strcmp(m, l1, int32(8800273))
			mBase = m.M
			if v19 != 0 {
				v21 = F_strcmp(m, l1, int32(8819077))
				mBase = m.M
				if v21 != 0 {
					v26 = F_strcmp(m, l1, int32(8812339))
					mBase = m.M
					if v26 == int32(0) {
						v29 = F_wc_InitSha256(m, l0)
						mBase = m.M
						v77 = base.B2i32(v29 == int32(0))
					} else {
						v33 = F_strcmp(m, l1, int32(8814951))
						mBase = m.M
						if v33 == int32(0) {
							v36 = F_wc_InitSha224(m, l0)
							mBase = m.M
							v77 = base.B2i32(v36 == int32(0))
						} else {
							v40 = F_strcmp(m, l1, int32(8814540))
							mBase = m.M
							if v40 == int32(0) {
								v43 = F_wc_InitSha384(m, l0)
								mBase = m.M
								v77 = base.B2i32(v43 == int32(0))
							} else {
								v47 = F_strcmp(m, l1, int32(8814979))
								mBase = m.M
								if v47 == int32(0) {
									v50 = F_wc_InitSha512_2(m, l0)
									mBase = m.M
									v77 = base.B2i32(v50 == int32(0))
								} else {
									v54 = F_strcmp(m, l1, int32(8812438))
									mBase = m.M
									if v54 == int32(0) {
										v57 = F_wc_InitSha512_3(m, l0)
										mBase = m.M
										v77 = base.B2i32(v57 == int32(0))
									} else {
										v61 = F_strcmp(m, l1, int32(8817854))
										mBase = m.M
										if v61 == int32(0) {
											v64 = F_wc_InitSha512_1(m, l0)
											mBase = m.M
											v77 = base.B2i32(v64 == int32(0))
										} else {
											v68 = F_strcmp(m, l1, int32(8813334))
											mBase = m.M
											if v68 == int32(0) {
												v71 = F_wc_InitMd5(m, l0)
												mBase = m.M
												v77 = base.B2i32(v71 == int32(0))
											} else {
												v74 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v74
												v77 = v74
											}
										}
									}
								}
							}
						}
					}
				} else {
					v22 = F_wc_InitSha(m, l0)
					mBase = m.M
					v77 = base.B2i32(v22 == int32(0))
				}
			} else {
				v22 = F_wc_InitSha(m, l0)
				mBase = m.M
				v77 = base.B2i32(v22 == int32(0))
			}
		}
	}
	return v77
}
func F_wolfSSL_EVP_EncryptFinal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v4 = int32(0)
	if l0 == v4 {
		v14 = v4
		return v14
	} else {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
		if v7 == int32(0) {
			v14 = v4
			return v14
		} else {
			v10 = F_wolfSSL_EVP_CipherFinal(m, l0, l1, l2)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				v14 = v10
				return v14
			}
		}
	}
}
func F_wolfSSL_EVP_MD_CTX_cleanup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		if v5 != 0 {
			F_wolfSSL_EVP_PKEY_free(m, v5)
			mBase = m.M
			v9 = m.ExcPending
			if v9 != 0 {
				return int32(0)
			} else {
				v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
				if v10 != 0 {
					F_wolfSSL_EVP_PKEY_free(m, v10)
					mBase = m.M
					v12 = m.ExcPending
					if v12 != 0 {
						return int32(0)
					} else {
						F_wolfSSL_Free(m, v4)
						mBase = m.M
						v14 = m.ExcPending
						if v14 != 0 {
							return int32(0)
						} else {
							v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
							if v16 != 0 {
								if l0 != 0 {
									v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
									switch v17 - int32(5) {
									case 0:
										F_wc_Sha224Free(m, l0)
										mBase = m.M
									case 1:
										F_wc_Sha224Free(m, l0)
										mBase = m.M
									case 2:
										F_wc_Sha512Free(m, l0)
										mBase = m.M
									case 3:
										F_wc_Sha512Free(m, l0)
										mBase = m.M
									default:
									}
									v24 = base.AtomicFence(m)
									base.MemoryFill(m, l0, int32(0), int32(552))
									v28 = base.AtomicFence(m)
								} else {
								}
								v221 = int32(1)
							} else {
								v30 = int32(1)
								v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
								switch v31 {
								case 0, 3, 4, 10, 11, 12, 13, 18, 19, 20:
									v221 = v30
								default:
									v221 = int32(0)
								case 5:
									if l0 != 0 {
										v34 = base.AtomicFence(m)
										v36 = l0 & int32(3)
										if v36 == int32(0) {
											base.MemoryFill(m, l0, int32(0), int32(112))
										} else {
											v43 = int32(4) - v36
											if v43 != 0 {
												base.MemoryFill(m, l0, int32(0), v43)
											} else {
											}
											v46 = l0 + v43
											v47 = int32(0)
											base.MemoryFill(m, v46, v47, int32(108))
											if v36 == v47 {
											} else {
												if v36 == int32(0) {
												} else {
													base.MemoryFill(m, v46+int32(108), int32(0), v36)
												}
											}
										}
										v60 = base.AtomicFence(m)
									} else {
									}
									v221 = v30
								case 6:
									if l0 != 0 {
										v66 = base.AtomicFence(m)
										v68 = l0 & int32(3)
										if v68 == int32(0) {
											base.MemoryFill(m, l0, int32(0), int32(112))
										} else {
											v75 = int32(4) - v68
											if v75 != 0 {
												base.MemoryFill(m, l0, int32(0), v75)
											} else {
											}
											v78 = l0 + v75
											v79 = int32(0)
											base.MemoryFill(m, v78, v79, int32(108))
											if v68 == v79 {
											} else {
												if v68 == int32(0) {
												} else {
													base.MemoryFill(m, v78+int32(108), int32(0), v68)
												}
											}
										}
										v92 = base.AtomicFence(m)
									} else {
									}
									v221 = v30
								case 7:
									if l0 != 0 {
										v98 = base.AtomicFence(m)
										v100 = l0 & int32(3)
										if v100 == int32(0) {
											base.MemoryFill(m, l0, int32(0), int32(224))
										} else {
											v107 = int32(4) - v100
											if v107 != 0 {
												base.MemoryFill(m, l0, int32(0), v107)
											} else {
											}
											v110 = l0 + v107
											v111 = int32(0)
											base.MemoryFill(m, v110, v111, int32(220))
											if v100 == v111 {
											} else {
												if v100 == int32(0) {
												} else {
													base.MemoryFill(m, v110+int32(220), int32(0), v100)
												}
											}
										}
										v124 = base.AtomicFence(m)
									} else {
									}
									v221 = v30
								case 8:
									if l0 != 0 {
										v130 = base.AtomicFence(m)
										v132 = l0 & int32(3)
										if v132 == int32(0) {
											base.MemoryFill(m, l0, int32(0), int32(224))
										} else {
											v139 = int32(4) - v132
											if v139 != 0 {
												base.MemoryFill(m, l0, int32(0), v139)
											} else {
											}
											v142 = l0 + v139
											v143 = int32(0)
											base.MemoryFill(m, v142, v143, int32(220))
											if v132 == v143 {
											} else {
												if v132 == int32(0) {
												} else {
													base.MemoryFill(m, v142+int32(220), int32(0), v132)
												}
											}
										}
										v156 = base.AtomicFence(m)
									} else {
									}
									v221 = v30
								case 16:
									if l0 != 0 {
										v162 = base.AtomicFence(m)
										v164 = l0 & int32(3)
										if v164 == int32(0) {
											base.MemoryFill(m, l0, int32(0), int32(224))
										} else {
											v171 = int32(4) - v164
											if v171 != 0 {
												base.MemoryFill(m, l0, int32(0), v171)
											} else {
											}
											v174 = l0 + v171
											v175 = int32(0)
											base.MemoryFill(m, v174, v175, int32(220))
											if v164 == v175 {
											} else {
												base.MemoryFill(m, v174+int32(220), int32(0), v164)
											}
										}
										v186 = base.AtomicFence(m)
									} else {
									}
									v221 = v30
								case 17:
									if l0 != 0 {
										v192 = base.AtomicFence(m)
										v194 = l0 & int32(3)
										if v194 == int32(0) {
											base.MemoryFill(m, l0, int32(0), int32(224))
										} else {
											v201 = int32(4) - v194
											if v201 != 0 {
												base.MemoryFill(m, l0, int32(0), v201)
											} else {
											}
											v204 = l0 + v201
											v205 = int32(0)
											base.MemoryFill(m, v204, v205, int32(220))
											if v194 == v205 {
											} else {
												base.MemoryFill(m, v204+int32(220), int32(0), v194)
											}
										}
										v216 = base.AtomicFence(m)
									} else {
									}
									v221 = v30
								}
							}
							v222 = base.AtomicFence(m)
							v223 = int32(0)
							base.MemoryFill(m, l0, v223, int32(568))
							v226 = base.AtomicFence(m)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v223
							return v221
						}
					}
				} else {
					F_wolfSSL_Free(m, v4)
					mBase = m.M
					v14 = m.ExcPending
					if v14 != 0 {
						return int32(0)
					} else {
						v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
						if v16 != 0 {
							if l0 != 0 {
								v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
								switch v17 - int32(5) {
								case 0:
									F_wc_Sha224Free(m, l0)
									mBase = m.M
								case 1:
									F_wc_Sha224Free(m, l0)
									mBase = m.M
								case 2:
									F_wc_Sha512Free(m, l0)
									mBase = m.M
								case 3:
									F_wc_Sha512Free(m, l0)
									mBase = m.M
								default:
								}
								v24 = base.AtomicFence(m)
								base.MemoryFill(m, l0, int32(0), int32(552))
								v28 = base.AtomicFence(m)
							} else {
							}
							v221 = int32(1)
						} else {
							v30 = int32(1)
							v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
							switch v31 {
							case 0, 3, 4, 10, 11, 12, 13, 18, 19, 20:
								v221 = v30
							default:
								v221 = int32(0)
							case 5:
								if l0 != 0 {
									v34 = base.AtomicFence(m)
									v36 = l0 & int32(3)
									if v36 == int32(0) {
										base.MemoryFill(m, l0, int32(0), int32(112))
									} else {
										v43 = int32(4) - v36
										if v43 != 0 {
											base.MemoryFill(m, l0, int32(0), v43)
										} else {
										}
										v46 = l0 + v43
										v47 = int32(0)
										base.MemoryFill(m, v46, v47, int32(108))
										if v36 == v47 {
										} else {
											if v36 == int32(0) {
											} else {
												base.MemoryFill(m, v46+int32(108), int32(0), v36)
											}
										}
									}
									v60 = base.AtomicFence(m)
								} else {
								}
								v221 = v30
							case 6:
								if l0 != 0 {
									v66 = base.AtomicFence(m)
									v68 = l0 & int32(3)
									if v68 == int32(0) {
										base.MemoryFill(m, l0, int32(0), int32(112))
									} else {
										v75 = int32(4) - v68
										if v75 != 0 {
											base.MemoryFill(m, l0, int32(0), v75)
										} else {
										}
										v78 = l0 + v75
										v79 = int32(0)
										base.MemoryFill(m, v78, v79, int32(108))
										if v68 == v79 {
										} else {
											if v68 == int32(0) {
											} else {
												base.MemoryFill(m, v78+int32(108), int32(0), v68)
											}
										}
									}
									v92 = base.AtomicFence(m)
								} else {
								}
								v221 = v30
							case 7:
								if l0 != 0 {
									v98 = base.AtomicFence(m)
									v100 = l0 & int32(3)
									if v100 == int32(0) {
										base.MemoryFill(m, l0, int32(0), int32(224))
									} else {
										v107 = int32(4) - v100
										if v107 != 0 {
											base.MemoryFill(m, l0, int32(0), v107)
										} else {
										}
										v110 = l0 + v107
										v111 = int32(0)
										base.MemoryFill(m, v110, v111, int32(220))
										if v100 == v111 {
										} else {
											if v100 == int32(0) {
											} else {
												base.MemoryFill(m, v110+int32(220), int32(0), v100)
											}
										}
									}
									v124 = base.AtomicFence(m)
								} else {
								}
								v221 = v30
							case 8:
								if l0 != 0 {
									v130 = base.AtomicFence(m)
									v132 = l0 & int32(3)
									if v132 == int32(0) {
										base.MemoryFill(m, l0, int32(0), int32(224))
									} else {
										v139 = int32(4) - v132
										if v139 != 0 {
											base.MemoryFill(m, l0, int32(0), v139)
										} else {
										}
										v142 = l0 + v139
										v143 = int32(0)
										base.MemoryFill(m, v142, v143, int32(220))
										if v132 == v143 {
										} else {
											if v132 == int32(0) {
											} else {
												base.MemoryFill(m, v142+int32(220), int32(0), v132)
											}
										}
									}
									v156 = base.AtomicFence(m)
								} else {
								}
								v221 = v30
							case 16:
								if l0 != 0 {
									v162 = base.AtomicFence(m)
									v164 = l0 & int32(3)
									if v164 == int32(0) {
										base.MemoryFill(m, l0, int32(0), int32(224))
									} else {
										v171 = int32(4) - v164
										if v171 != 0 {
											base.MemoryFill(m, l0, int32(0), v171)
										} else {
										}
										v174 = l0 + v171
										v175 = int32(0)
										base.MemoryFill(m, v174, v175, int32(220))
										if v164 == v175 {
										} else {
											base.MemoryFill(m, v174+int32(220), int32(0), v164)
										}
									}
									v186 = base.AtomicFence(m)
								} else {
								}
								v221 = v30
							case 17:
								if l0 != 0 {
									v192 = base.AtomicFence(m)
									v194 = l0 & int32(3)
									if v194 == int32(0) {
										base.MemoryFill(m, l0, int32(0), int32(224))
									} else {
										v201 = int32(4) - v194
										if v201 != 0 {
											base.MemoryFill(m, l0, int32(0), v201)
										} else {
										}
										v204 = l0 + v201
										v205 = int32(0)
										base.MemoryFill(m, v204, v205, int32(220))
										if v194 == v205 {
										} else {
											base.MemoryFill(m, v204+int32(220), int32(0), v194)
										}
									}
									v216 = base.AtomicFence(m)
								} else {
								}
								v221 = v30
							}
						}
						v222 = base.AtomicFence(m)
						v223 = int32(0)
						base.MemoryFill(m, l0, v223, int32(568))
						v226 = base.AtomicFence(m)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v223
						return v221
					}
				}
			}
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
			if v10 != 0 {
				F_wolfSSL_EVP_PKEY_free(m, v10)
				mBase = m.M
				v12 = m.ExcPending
				if v12 != 0 {
					return int32(0)
				} else {
					F_wolfSSL_Free(m, v4)
					mBase = m.M
					v14 = m.ExcPending
					if v14 != 0 {
						return int32(0)
					} else {
						v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
						if v16 != 0 {
							if l0 != 0 {
								v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
								switch v17 - int32(5) {
								case 0:
									F_wc_Sha224Free(m, l0)
									mBase = m.M
								case 1:
									F_wc_Sha224Free(m, l0)
									mBase = m.M
								case 2:
									F_wc_Sha512Free(m, l0)
									mBase = m.M
								case 3:
									F_wc_Sha512Free(m, l0)
									mBase = m.M
								default:
								}
								v24 = base.AtomicFence(m)
								base.MemoryFill(m, l0, int32(0), int32(552))
								v28 = base.AtomicFence(m)
							} else {
							}
							v221 = int32(1)
						} else {
							v30 = int32(1)
							v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
							switch v31 {
							case 0, 3, 4, 10, 11, 12, 13, 18, 19, 20:
								v221 = v30
							default:
								v221 = int32(0)
							case 5:
								if l0 != 0 {
									v34 = base.AtomicFence(m)
									v36 = l0 & int32(3)
									if v36 == int32(0) {
										base.MemoryFill(m, l0, int32(0), int32(112))
									} else {
										v43 = int32(4) - v36
										if v43 != 0 {
											base.MemoryFill(m, l0, int32(0), v43)
										} else {
										}
										v46 = l0 + v43
										v47 = int32(0)
										base.MemoryFill(m, v46, v47, int32(108))
										if v36 == v47 {
										} else {
											if v36 == int32(0) {
											} else {
												base.MemoryFill(m, v46+int32(108), int32(0), v36)
											}
										}
									}
									v60 = base.AtomicFence(m)
								} else {
								}
								v221 = v30
							case 6:
								if l0 != 0 {
									v66 = base.AtomicFence(m)
									v68 = l0 & int32(3)
									if v68 == int32(0) {
										base.MemoryFill(m, l0, int32(0), int32(112))
									} else {
										v75 = int32(4) - v68
										if v75 != 0 {
											base.MemoryFill(m, l0, int32(0), v75)
										} else {
										}
										v78 = l0 + v75
										v79 = int32(0)
										base.MemoryFill(m, v78, v79, int32(108))
										if v68 == v79 {
										} else {
											if v68 == int32(0) {
											} else {
												base.MemoryFill(m, v78+int32(108), int32(0), v68)
											}
										}
									}
									v92 = base.AtomicFence(m)
								} else {
								}
								v221 = v30
							case 7:
								if l0 != 0 {
									v98 = base.AtomicFence(m)
									v100 = l0 & int32(3)
									if v100 == int32(0) {
										base.MemoryFill(m, l0, int32(0), int32(224))
									} else {
										v107 = int32(4) - v100
										if v107 != 0 {
											base.MemoryFill(m, l0, int32(0), v107)
										} else {
										}
										v110 = l0 + v107
										v111 = int32(0)
										base.MemoryFill(m, v110, v111, int32(220))
										if v100 == v111 {
										} else {
											if v100 == int32(0) {
											} else {
												base.MemoryFill(m, v110+int32(220), int32(0), v100)
											}
										}
									}
									v124 = base.AtomicFence(m)
								} else {
								}
								v221 = v30
							case 8:
								if l0 != 0 {
									v130 = base.AtomicFence(m)
									v132 = l0 & int32(3)
									if v132 == int32(0) {
										base.MemoryFill(m, l0, int32(0), int32(224))
									} else {
										v139 = int32(4) - v132
										if v139 != 0 {
											base.MemoryFill(m, l0, int32(0), v139)
										} else {
										}
										v142 = l0 + v139
										v143 = int32(0)
										base.MemoryFill(m, v142, v143, int32(220))
										if v132 == v143 {
										} else {
											if v132 == int32(0) {
											} else {
												base.MemoryFill(m, v142+int32(220), int32(0), v132)
											}
										}
									}
									v156 = base.AtomicFence(m)
								} else {
								}
								v221 = v30
							case 16:
								if l0 != 0 {
									v162 = base.AtomicFence(m)
									v164 = l0 & int32(3)
									if v164 == int32(0) {
										base.MemoryFill(m, l0, int32(0), int32(224))
									} else {
										v171 = int32(4) - v164
										if v171 != 0 {
											base.MemoryFill(m, l0, int32(0), v171)
										} else {
										}
										v174 = l0 + v171
										v175 = int32(0)
										base.MemoryFill(m, v174, v175, int32(220))
										if v164 == v175 {
										} else {
											base.MemoryFill(m, v174+int32(220), int32(0), v164)
										}
									}
									v186 = base.AtomicFence(m)
								} else {
								}
								v221 = v30
							case 17:
								if l0 != 0 {
									v192 = base.AtomicFence(m)
									v194 = l0 & int32(3)
									if v194 == int32(0) {
										base.MemoryFill(m, l0, int32(0), int32(224))
									} else {
										v201 = int32(4) - v194
										if v201 != 0 {
											base.MemoryFill(m, l0, int32(0), v201)
										} else {
										}
										v204 = l0 + v201
										v205 = int32(0)
										base.MemoryFill(m, v204, v205, int32(220))
										if v194 == v205 {
										} else {
											base.MemoryFill(m, v204+int32(220), int32(0), v194)
										}
									}
									v216 = base.AtomicFence(m)
								} else {
								}
								v221 = v30
							}
						}
						v222 = base.AtomicFence(m)
						v223 = int32(0)
						base.MemoryFill(m, l0, v223, int32(568))
						v226 = base.AtomicFence(m)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v223
						return v221
					}
				}
			} else {
				F_wolfSSL_Free(m, v4)
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return int32(0)
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
					if v16 != 0 {
						if l0 != 0 {
							v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
							switch v17 - int32(5) {
							case 0:
								F_wc_Sha224Free(m, l0)
								mBase = m.M
							case 1:
								F_wc_Sha224Free(m, l0)
								mBase = m.M
							case 2:
								F_wc_Sha512Free(m, l0)
								mBase = m.M
							case 3:
								F_wc_Sha512Free(m, l0)
								mBase = m.M
							default:
							}
							v24 = base.AtomicFence(m)
							base.MemoryFill(m, l0, int32(0), int32(552))
							v28 = base.AtomicFence(m)
						} else {
						}
						v221 = int32(1)
					} else {
						v30 = int32(1)
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
						switch v31 {
						case 0, 3, 4, 10, 11, 12, 13, 18, 19, 20:
							v221 = v30
						default:
							v221 = int32(0)
						case 5:
							if l0 != 0 {
								v34 = base.AtomicFence(m)
								v36 = l0 & int32(3)
								if v36 == int32(0) {
									base.MemoryFill(m, l0, int32(0), int32(112))
								} else {
									v43 = int32(4) - v36
									if v43 != 0 {
										base.MemoryFill(m, l0, int32(0), v43)
									} else {
									}
									v46 = l0 + v43
									v47 = int32(0)
									base.MemoryFill(m, v46, v47, int32(108))
									if v36 == v47 {
									} else {
										if v36 == int32(0) {
										} else {
											base.MemoryFill(m, v46+int32(108), int32(0), v36)
										}
									}
								}
								v60 = base.AtomicFence(m)
							} else {
							}
							v221 = v30
						case 6:
							if l0 != 0 {
								v66 = base.AtomicFence(m)
								v68 = l0 & int32(3)
								if v68 == int32(0) {
									base.MemoryFill(m, l0, int32(0), int32(112))
								} else {
									v75 = int32(4) - v68
									if v75 != 0 {
										base.MemoryFill(m, l0, int32(0), v75)
									} else {
									}
									v78 = l0 + v75
									v79 = int32(0)
									base.MemoryFill(m, v78, v79, int32(108))
									if v68 == v79 {
									} else {
										if v68 == int32(0) {
										} else {
											base.MemoryFill(m, v78+int32(108), int32(0), v68)
										}
									}
								}
								v92 = base.AtomicFence(m)
							} else {
							}
							v221 = v30
						case 7:
							if l0 != 0 {
								v98 = base.AtomicFence(m)
								v100 = l0 & int32(3)
								if v100 == int32(0) {
									base.MemoryFill(m, l0, int32(0), int32(224))
								} else {
									v107 = int32(4) - v100
									if v107 != 0 {
										base.MemoryFill(m, l0, int32(0), v107)
									} else {
									}
									v110 = l0 + v107
									v111 = int32(0)
									base.MemoryFill(m, v110, v111, int32(220))
									if v100 == v111 {
									} else {
										if v100 == int32(0) {
										} else {
											base.MemoryFill(m, v110+int32(220), int32(0), v100)
										}
									}
								}
								v124 = base.AtomicFence(m)
							} else {
							}
							v221 = v30
						case 8:
							if l0 != 0 {
								v130 = base.AtomicFence(m)
								v132 = l0 & int32(3)
								if v132 == int32(0) {
									base.MemoryFill(m, l0, int32(0), int32(224))
								} else {
									v139 = int32(4) - v132
									if v139 != 0 {
										base.MemoryFill(m, l0, int32(0), v139)
									} else {
									}
									v142 = l0 + v139
									v143 = int32(0)
									base.MemoryFill(m, v142, v143, int32(220))
									if v132 == v143 {
									} else {
										if v132 == int32(0) {
										} else {
											base.MemoryFill(m, v142+int32(220), int32(0), v132)
										}
									}
								}
								v156 = base.AtomicFence(m)
							} else {
							}
							v221 = v30
						case 16:
							if l0 != 0 {
								v162 = base.AtomicFence(m)
								v164 = l0 & int32(3)
								if v164 == int32(0) {
									base.MemoryFill(m, l0, int32(0), int32(224))
								} else {
									v171 = int32(4) - v164
									if v171 != 0 {
										base.MemoryFill(m, l0, int32(0), v171)
									} else {
									}
									v174 = l0 + v171
									v175 = int32(0)
									base.MemoryFill(m, v174, v175, int32(220))
									if v164 == v175 {
									} else {
										base.MemoryFill(m, v174+int32(220), int32(0), v164)
									}
								}
								v186 = base.AtomicFence(m)
							} else {
							}
							v221 = v30
						case 17:
							if l0 != 0 {
								v192 = base.AtomicFence(m)
								v194 = l0 & int32(3)
								if v194 == int32(0) {
									base.MemoryFill(m, l0, int32(0), int32(224))
								} else {
									v201 = int32(4) - v194
									if v201 != 0 {
										base.MemoryFill(m, l0, int32(0), v201)
									} else {
									}
									v204 = l0 + v201
									v205 = int32(0)
									base.MemoryFill(m, v204, v205, int32(220))
									if v194 == v205 {
									} else {
										base.MemoryFill(m, v204+int32(220), int32(0), v194)
									}
								}
								v216 = base.AtomicFence(m)
							} else {
							}
							v221 = v30
						}
					}
					v222 = base.AtomicFence(m)
					v223 = int32(0)
					base.MemoryFill(m, l0, v223, int32(568))
					v226 = base.AtomicFence(m)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v223
					return v221
				}
			}
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
		if v16 != 0 {
			if l0 != 0 {
				v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
				switch v17 - int32(5) {
				case 0:
					F_wc_Sha224Free(m, l0)
					mBase = m.M
				case 1:
					F_wc_Sha224Free(m, l0)
					mBase = m.M
				case 2:
					F_wc_Sha512Free(m, l0)
					mBase = m.M
				case 3:
					F_wc_Sha512Free(m, l0)
					mBase = m.M
				default:
				}
				v24 = base.AtomicFence(m)
				base.MemoryFill(m, l0, int32(0), int32(552))
				v28 = base.AtomicFence(m)
			} else {
			}
			v221 = int32(1)
		} else {
			v30 = int32(1)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
			switch v31 {
			case 0, 3, 4, 10, 11, 12, 13, 18, 19, 20:
				v221 = v30
			default:
				v221 = int32(0)
			case 5:
				if l0 != 0 {
					v34 = base.AtomicFence(m)
					v36 = l0 & int32(3)
					if v36 == int32(0) {
						base.MemoryFill(m, l0, int32(0), int32(112))
					} else {
						v43 = int32(4) - v36
						if v43 != 0 {
							base.MemoryFill(m, l0, int32(0), v43)
						} else {
						}
						v46 = l0 + v43
						v47 = int32(0)
						base.MemoryFill(m, v46, v47, int32(108))
						if v36 == v47 {
						} else {
							if v36 == int32(0) {
							} else {
								base.MemoryFill(m, v46+int32(108), int32(0), v36)
							}
						}
					}
					v60 = base.AtomicFence(m)
				} else {
				}
				v221 = v30
			case 6:
				if l0 != 0 {
					v66 = base.AtomicFence(m)
					v68 = l0 & int32(3)
					if v68 == int32(0) {
						base.MemoryFill(m, l0, int32(0), int32(112))
					} else {
						v75 = int32(4) - v68
						if v75 != 0 {
							base.MemoryFill(m, l0, int32(0), v75)
						} else {
						}
						v78 = l0 + v75
						v79 = int32(0)
						base.MemoryFill(m, v78, v79, int32(108))
						if v68 == v79 {
						} else {
							if v68 == int32(0) {
							} else {
								base.MemoryFill(m, v78+int32(108), int32(0), v68)
							}
						}
					}
					v92 = base.AtomicFence(m)
				} else {
				}
				v221 = v30
			case 7:
				if l0 != 0 {
					v98 = base.AtomicFence(m)
					v100 = l0 & int32(3)
					if v100 == int32(0) {
						base.MemoryFill(m, l0, int32(0), int32(224))
					} else {
						v107 = int32(4) - v100
						if v107 != 0 {
							base.MemoryFill(m, l0, int32(0), v107)
						} else {
						}
						v110 = l0 + v107
						v111 = int32(0)
						base.MemoryFill(m, v110, v111, int32(220))
						if v100 == v111 {
						} else {
							if v100 == int32(0) {
							} else {
								base.MemoryFill(m, v110+int32(220), int32(0), v100)
							}
						}
					}
					v124 = base.AtomicFence(m)
				} else {
				}
				v221 = v30
			case 8:
				if l0 != 0 {
					v130 = base.AtomicFence(m)
					v132 = l0 & int32(3)
					if v132 == int32(0) {
						base.MemoryFill(m, l0, int32(0), int32(224))
					} else {
						v139 = int32(4) - v132
						if v139 != 0 {
							base.MemoryFill(m, l0, int32(0), v139)
						} else {
						}
						v142 = l0 + v139
						v143 = int32(0)
						base.MemoryFill(m, v142, v143, int32(220))
						if v132 == v143 {
						} else {
							if v132 == int32(0) {
							} else {
								base.MemoryFill(m, v142+int32(220), int32(0), v132)
							}
						}
					}
					v156 = base.AtomicFence(m)
				} else {
				}
				v221 = v30
			case 16:
				if l0 != 0 {
					v162 = base.AtomicFence(m)
					v164 = l0 & int32(3)
					if v164 == int32(0) {
						base.MemoryFill(m, l0, int32(0), int32(224))
					} else {
						v171 = int32(4) - v164
						if v171 != 0 {
							base.MemoryFill(m, l0, int32(0), v171)
						} else {
						}
						v174 = l0 + v171
						v175 = int32(0)
						base.MemoryFill(m, v174, v175, int32(220))
						if v164 == v175 {
						} else {
							base.MemoryFill(m, v174+int32(220), int32(0), v164)
						}
					}
					v186 = base.AtomicFence(m)
				} else {
				}
				v221 = v30
			case 17:
				if l0 != 0 {
					v192 = base.AtomicFence(m)
					v194 = l0 & int32(3)
					if v194 == int32(0) {
						base.MemoryFill(m, l0, int32(0), int32(224))
					} else {
						v201 = int32(4) - v194
						if v201 != 0 {
							base.MemoryFill(m, l0, int32(0), v201)
						} else {
						}
						v204 = l0 + v201
						v205 = int32(0)
						base.MemoryFill(m, v204, v205, int32(220))
						if v194 == v205 {
						} else {
							base.MemoryFill(m, v204+int32(220), int32(0), v194)
						}
					}
					v216 = base.AtomicFence(m)
				} else {
				}
				v221 = v30
			}
		}
		v222 = base.AtomicFence(m)
		v223 = int32(0)
		base.MemoryFill(m, l0, v223, int32(568))
		v226 = base.AtomicFence(m)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v223
		return v221
	}
}
func F_wolfSSL_EVP_MD_CTX_init(m *base.Module, l0 int32) {
	base.MemoryFill(m, l0, int32(0), int32(568))
	return
}
func F_wolfSSL_EVP_MD_CTX_md(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	v2 = int32(0)
	if l0 == v2 {
		v19 = v2
		return v19
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
		if v5 != 0 {
			return int32(8796631)
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
			v10 = v8 - int32(3)
			if base.Ui32(int32(14)) < base.Ui32(v10) {
				v19 = v2
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10<<(uint(int32(2))%32)+int32(18536424))), 0, 4)))
				v19 = v17
			}
			return v19
		}
	}
}
func F_wolfSSL_EVP_PKEY_CTX_free(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v7 != 0 {
			F_wolfSSL_EVP_PKEY_free(m, v7)
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				return int32(0)
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v12 != 0 {
					F_wolfSSL_EVP_PKEY_free(m, v12)
					mBase = m.M
					v14 = m.ExcPending
					if v14 != 0 {
						return int32(0)
					} else {
						F_wolfSSL_Free(m, l0)
						mBase = m.M
						v16 = m.ExcPending
						if v16 != 0 {
							return int32(0)
						} else {
							return int32(1)
						}
					}
				} else {
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v16 = m.ExcPending
					if v16 != 0 {
						return int32(0)
					} else {
						return int32(1)
					}
				}
			}
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v12 != 0 {
				F_wolfSSL_EVP_PKEY_free(m, v12)
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return int32(0)
				} else {
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v16 = m.ExcPending
					if v16 != 0 {
						return int32(0)
					} else {
						return int32(1)
					}
				}
			} else {
				F_wolfSSL_Free(m, l0)
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					return int32(0)
				} else {
					return int32(1)
				}
			}
		}
	}
}
func F_wolfSSL_EVP_PKEY_CTX_set_rsa_mgf1_md(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_EVP_PKEY_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v86 int32
	_ = v86
	if l0 == int32(0) {
		return
	} else {
		v7 = l0 + int32(16)
		v8 = int32(1)
		v10 = base.AtomicRmwSub32(m, v7, int32(0), v8)
		if v10 != v8 {
			return
		} else {
			v15 = F_wc_FreeRng(m, l0+int32(36))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if v17 != 0 {
					F_wolfSSL_Free(m, v17)
					mBase = m.M
					v19 = m.ExcPending
					if v19 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						switch v22 - int32(16) {
						case 0:
							v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							if v25 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return
								} else {
									return
								}
							} else {
								v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
								if v28&int32(8) == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										return
									} else {
										return
									}
								} else {
									F_wolfSSL_RSA_free(m, v25)
									mBase = m.M
									v34 = m.ExcPending
									if v34 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
										F_wolfSSL_Free(m, l0)
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
											return
										} else {
											return
										}
									}
								}
							}
						case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								return
							} else {
								return
							}
						case 2:
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
							if v37 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return
								} else {
									return
								}
							} else {
								v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
								if v40&int32(2) == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										return
									} else {
										return
									}
								} else {
									F_wolfSSL_EC_KEY_free(m, v37)
									mBase = m.M
									v46 = m.ExcPending
									if v46 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
										F_wolfSSL_Free(m, l0)
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
											return
										} else {
											return
										}
									}
								}
							}
						case 12:
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							if v49 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return
								} else {
									return
								}
							} else {
								v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
								if v52&int32(1) == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										return
									} else {
										return
									}
								} else {
									F_wolfSSL_DH_free(m, v49)
									mBase = m.M
									v58 = m.ExcPending
									if v58 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
										F_wolfSSL_Free(m, l0)
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
											return
										} else {
											return
										}
									}
								}
							}
						default:
							if v22 != int32(1036) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return
								} else {
									return
								}
							} else {
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
								if v63 != 0 {
									F_wolfSSL_Free(m, v63)
									mBase = m.M
									v65 = m.ExcPending
									if v65 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(0)
										v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
										if v68 != 0 {
											F_wolfSSL_Free(m, v68)
											mBase = m.M
											v70 = m.ExcPending
											if v70 != 0 {
												return
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
												if v73 != 0 {
													F_wolfSSL_Free(m, v73)
													mBase = m.M
													v75 = m.ExcPending
													if v75 != 0 {
														return
													} else {
														v76 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v76
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v76
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
														F_wolfSSL_Free(m, l0)
														mBase = m.M
														v86 = m.ExcPending
														if v86 != 0 {
															return
														} else {
															return
														}
													}
												} else {
													v76 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v76
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v76
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
													F_wolfSSL_Free(m, l0)
													mBase = m.M
													v86 = m.ExcPending
													if v86 != 0 {
														return
													} else {
														return
													}
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
											if v73 != 0 {
												F_wolfSSL_Free(m, v73)
												mBase = m.M
												v75 = m.ExcPending
												if v75 != 0 {
													return
												} else {
													v76 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v76
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v76
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
													F_wolfSSL_Free(m, l0)
													mBase = m.M
													v86 = m.ExcPending
													if v86 != 0 {
														return
													} else {
														return
													}
												}
											} else {
												v76 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v76
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v76
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
												F_wolfSSL_Free(m, l0)
												mBase = m.M
												v86 = m.ExcPending
												if v86 != 0 {
													return
												} else {
													return
												}
											}
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(0)
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
									if v68 != 0 {
										F_wolfSSL_Free(m, v68)
										mBase = m.M
										v70 = m.ExcPending
										if v70 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
											if v73 != 0 {
												F_wolfSSL_Free(m, v73)
												mBase = m.M
												v75 = m.ExcPending
												if v75 != 0 {
													return
												} else {
													v76 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v76
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v76
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
													F_wolfSSL_Free(m, l0)
													mBase = m.M
													v86 = m.ExcPending
													if v86 != 0 {
														return
													} else {
														return
													}
												}
											} else {
												v76 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v76
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v76
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
												F_wolfSSL_Free(m, l0)
												mBase = m.M
												v86 = m.ExcPending
												if v86 != 0 {
													return
												} else {
													return
												}
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
										if v73 != 0 {
											F_wolfSSL_Free(m, v73)
											mBase = m.M
											v75 = m.ExcPending
											if v75 != 0 {
												return
											} else {
												v76 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v76
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v76
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
												F_wolfSSL_Free(m, l0)
												mBase = m.M
												v86 = m.ExcPending
												if v86 != 0 {
													return
												} else {
													return
												}
											}
										} else {
											v76 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v76
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v76
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
											F_wolfSSL_Free(m, l0)
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
												return
											} else {
												return
											}
										}
									}
								}
							}
						}
					}
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					switch v22 - int32(16) {
					case 0:
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						if v25 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								return
							} else {
								return
							}
						} else {
							v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
							if v28&int32(8) == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return
								} else {
									return
								}
							} else {
								F_wolfSSL_RSA_free(m, v25)
								mBase = m.M
								v34 = m.ExcPending
								if v34 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11:
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
						F_wolfSSL_Free(m, l0)
						mBase = m.M
						v86 = m.ExcPending
						if v86 != 0 {
							return
						} else {
							return
						}
					case 2:
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						if v37 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								return
							} else {
								return
							}
						} else {
							v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
							if v40&int32(2) == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return
								} else {
									return
								}
							} else {
								F_wolfSSL_EC_KEY_free(m, v37)
								mBase = m.M
								v46 = m.ExcPending
								if v46 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					case 12:
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						if v49 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								return
							} else {
								return
							}
						} else {
							v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
							if v52&int32(1) == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return
								} else {
									return
								}
							} else {
								F_wolfSSL_DH_free(m, v49)
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					default:
						if v22 != int32(1036) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								return
							} else {
								return
							}
						} else {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
							if v63 != 0 {
								F_wolfSSL_Free(m, v63)
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(0)
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
									if v68 != 0 {
										F_wolfSSL_Free(m, v68)
										mBase = m.M
										v70 = m.ExcPending
										if v70 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
											if v73 != 0 {
												F_wolfSSL_Free(m, v73)
												mBase = m.M
												v75 = m.ExcPending
												if v75 != 0 {
													return
												} else {
													v76 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v76
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v76
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
													F_wolfSSL_Free(m, l0)
													mBase = m.M
													v86 = m.ExcPending
													if v86 != 0 {
														return
													} else {
														return
													}
												}
											} else {
												v76 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v76
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v76
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
												F_wolfSSL_Free(m, l0)
												mBase = m.M
												v86 = m.ExcPending
												if v86 != 0 {
													return
												} else {
													return
												}
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
										if v73 != 0 {
											F_wolfSSL_Free(m, v73)
											mBase = m.M
											v75 = m.ExcPending
											if v75 != 0 {
												return
											} else {
												v76 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v76
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v76
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
												F_wolfSSL_Free(m, l0)
												mBase = m.M
												v86 = m.ExcPending
												if v86 != 0 {
													return
												} else {
													return
												}
											}
										} else {
											v76 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v76
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v76
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
											F_wolfSSL_Free(m, l0)
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
												return
											} else {
												return
											}
										}
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(0)
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
								if v68 != 0 {
									F_wolfSSL_Free(m, v68)
									mBase = m.M
									v70 = m.ExcPending
									if v70 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
										if v73 != 0 {
											F_wolfSSL_Free(m, v73)
											mBase = m.M
											v75 = m.ExcPending
											if v75 != 0 {
												return
											} else {
												v76 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v76
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v76
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
												F_wolfSSL_Free(m, l0)
												mBase = m.M
												v86 = m.ExcPending
												if v86 != 0 {
													return
												} else {
													return
												}
											}
										} else {
											v76 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v76
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v76
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
											F_wolfSSL_Free(m, l0)
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
												return
											} else {
												return
											}
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
									if v73 != 0 {
										F_wolfSSL_Free(m, v73)
										mBase = m.M
										v75 = m.ExcPending
										if v75 != 0 {
											return
										} else {
											v76 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v76
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v76
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
											F_wolfSSL_Free(m, l0)
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
												return
											} else {
												return
											}
										}
									} else {
										v76 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v76
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v76
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
										F_wolfSSL_Free(m, l0)
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
											return
										} else {
											return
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
func F_wolfSSL_EVP_PKEY_get0_hmac(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v3 = int32(0)
	if l0 == v3 {
		v11 = v3
	} else {
		if l1 == int32(0) {
			v11 = v3
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v8
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v11 = v10
		}
	}
	return v11
}
func F_wolfSSL_EVP_PKEY_type(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v4 = l0 - int32(16)
	if base.Ui32(v4) <= base.Ui32(int32(12)) {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(15930296))), 0, 1))))
		v10 = v9
	} else {
		v10 = int32(0)
	}
	return v10
}
func F_wolfSSL_EVP_aes_128_ecb(m *base.Module) int32 {
	return int32(15921965)
}
func F_wolfSSL_EVP_aes_128_gcm(m *base.Module) int32 {
	return int32(15921893)
}
func F_wolfSSL_EVP_aes_192_ctr(m *base.Module) int32 {
	return int32(15921941)
}
func F_wolfSSL_EVP_get_cipherbynid(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	var v44 int32
	_ = v44
	v2 = int32(0)
	if l0 <= int32(894) {
		switch l0 - int32(418) {
		case 0:
			return int32(15921965)
		case 1:
			return int32(15929441)
		case 2, 3, 6, 7:
			v44 = v2
			return v44
		case 4:
			return int32(15921977)
		case 5:
			return int32(15929453)
		case 8:
			return int32(15921989)
		case 9:
			return int32(15929465)
		default:
			switch l0 - int32(31) {
			case 0:
				return int32(15929477)
			default:
				v44 = v2
				return v44
			case 13:
				return int32(15929485)
			}
		}
	} else {
		switch l0 - int32(895) {
		case 0:
			return int32(15921893)
		case 1, 2, 4, 5, 7, 8:
			v44 = v2
			return v44
		case 3:
			return int32(15921905)
		case 6:
			return int32(15921917)
		case 9:
			return int32(15921929)
		case 10:
			return int32(15921941)
		case 11:
			return int32(15921953)
		default:
			switch l0 - int32(1018) {
			case 0:
				return int32(15922016)
			case 1:
				v44 = int32(15922034)
				return v44
			default:
				v44 = v2
				return v44
			}
		}
	}
}
func F_wolfSSL_EVP_md5(m *base.Module) int32 {
	var v2 int32
	_ = v2
	v2 = F_wolfSSL_EVP_get_digestbyname(m, int32(8813334))
	return v2
}
func F_wolfssl_evp_md_to_hash_type(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812339, 0, 1))))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v8 == int32(0) {
		v31 = v7
		v32 = v8
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return v236
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v233
	v236 = int32(0)
	goto L1
L3:
	;
	if v32-v31 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	goto L3
L5:
	;
	if v7 != v8 {
		v31 = v7
		v32 = v8
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v16 = l0 + int32(1)
	v17 = int32(8812340)
	goto L7
L7:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	if v21 == int32(0) {
		v31 = v20
		v32 = v21
		goto L4
	} else {
		goto L9
	}
L8:
	;
	v31 = v20
	v32 = v21
	goto L4
L9:
	;
	v24 = int32(1)
	if v20 == v21 {
		v16 = v16 + v24
		v17 = v17 + v24
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	v233 = int32(6)
	goto L2
L12:
	;
	goto L13
L13:
	;
	v37 = int32(4)
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8800273, 0, 1))))
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v42 == int32(0) {
		v65 = v41
		v66 = v42
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if v66-v65 == int32(0) {
		v233 = v37
		goto L2
	} else {
		goto L22
	}
L15:
	;
	goto L14
L16:
	;
	if v41 != v42 {
		v65 = v41
		v66 = v42
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v50 = l0 + int32(1)
	v51 = int32(8800274)
	goto L18
L18:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	if v55 == int32(0) {
		v65 = v54
		v66 = v55
		goto L15
	} else {
		goto L20
	}
L19:
	;
	v65 = v54
	v66 = v55
	goto L15
L20:
	;
	v58 = int32(1)
	if v54 == v55 {
		v50 = v50 + v58
		v51 = v51 + v58
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8819077, 0, 1))))
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v74 == int32(0) {
		v97 = v73
		v98 = v74
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v98-v97 == int32(0) {
		v233 = v37
		goto L2
	} else {
		goto L31
	}
L24:
	;
	goto L23
L25:
	;
	if v73 != v74 {
		v97 = v73
		v98 = v74
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v82 = l0 + int32(1)
	v83 = int32(8819078)
	goto L27
L27:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	if v87 == int32(0) {
		v97 = v86
		v98 = v87
		goto L24
	} else {
		goto L29
	}
L28:
	;
	v97 = v86
	v98 = v87
	goto L24
L29:
	;
	v90 = int32(1)
	if v86 == v87 {
		v82 = v82 + v90
		v83 = v83 + v90
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814951, 0, 1))))
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v106 == int32(0) {
		v129 = v105
		v130 = v106
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v130-v129 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L33:
	;
	goto L32
L34:
	;
	if v105 != v106 {
		v129 = v105
		v130 = v106
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v114 = l0 + int32(1)
	v115 = int32(8814952)
	goto L36
L36:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	if v119 == int32(0) {
		v129 = v118
		v130 = v119
		goto L33
	} else {
		goto L38
	}
L37:
	;
	v129 = v118
	v130 = v119
	goto L33
L38:
	;
	v122 = int32(1)
	if v118 == v119 {
		v114 = v114 + v122
		v115 = v115 + v122
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v233 = int32(5)
	goto L2
L41:
	;
	goto L42
L42:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814540, 0, 1))))
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v139 == int32(0) {
		v162 = v138
		v163 = v139
		goto L44
	} else {
		goto L45
	}
L43:
	;
	if v163-v162 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L44:
	;
	goto L43
L45:
	;
	if v138 != v139 {
		v162 = v138
		v163 = v139
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v147 = l0 + int32(1)
	v148 = int32(8814541)
	goto L47
L47:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))))
	if v152 == int32(0) {
		v162 = v151
		v163 = v152
		goto L44
	} else {
		goto L49
	}
L48:
	;
	v162 = v151
	v163 = v152
	goto L44
L49:
	;
	v155 = int32(1)
	if v151 == v152 {
		v147 = v147 + v155
		v148 = v148 + v155
		goto L47
	} else {
		goto L50
	}
L50:
	;
	goto L48
L51:
	;
	v233 = int32(7)
	goto L2
L52:
	;
	goto L53
L53:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817854, 0, 1))))
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v172 == int32(0) {
		v195 = v171
		v196 = v172
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if v196-v195 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L55:
	;
	goto L54
L56:
	;
	if v171 != v172 {
		v195 = v171
		v196 = v172
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v180 = l0 + int32(1)
	v181 = int32(8817855)
	goto L58
L58:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
	if v185 == int32(0) {
		v195 = v184
		v196 = v185
		goto L55
	} else {
		goto L60
	}
L59:
	;
	v195 = v184
	v196 = v185
	goto L55
L60:
	;
	v188 = int32(1)
	if v184 == v185 {
		v180 = v180 + v188
		v181 = v181 + v188
		goto L58
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	v233 = int32(8)
	goto L2
L63:
	;
	goto L64
L64:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813334, 0, 1))))
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v206 == int32(0) {
		v229 = v205
		v230 = v206
		goto L66
	} else {
		goto L67
	}
L65:
	;
	if v230-v229 != 0 {
		v236 = int32(-173)
		goto L1
	} else {
		goto L73
	}
L66:
	;
	goto L65
L67:
	;
	if v205 != v206 {
		v229 = v205
		v230 = v206
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v214 = l0 + int32(1)
	v215 = int32(8813335)
	goto L69
L69:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))))
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	if v219 == int32(0) {
		v229 = v218
		v230 = v219
		goto L66
	} else {
		goto L71
	}
L70:
	;
	v229 = v218
	v230 = v219
	goto L66
L71:
	;
	v222 = int32(1)
	if v218 == v219 {
		v214 = v214 + v222
		v215 = v215 + v222
		goto L69
	} else {
		goto L72
	}
L72:
	;
	goto L70
L73:
	;
	v233 = int32(3)
	goto L2
}
