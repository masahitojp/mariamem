package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_GENERAL_NAME_set0_othername(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	v4 = int32(0)
	if l0 == v4 {
		v72 = v4
		return v72
	} else {
		if l1 == int32(0) {
			v72 = v4
			return v72
		} else {
			if l2 == int32(0) {
				v72 = v4
				return v72
			} else {
				v11 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return int32(0)
				} else {
					if v11 == int32(0) {
						v72 = v4
						return v72
					} else {
						F_wolfSSL_GENERAL_NAME_type_free(m, l0)
						mBase = m.M
						v18 = m.ExcPending
						if v18 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
							v22 = F_wolfSSL_Malloc(m, int32(8))
							mBase = m.M
							v23 = m.ExcPending
							if v23 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v22
								if v22 == int32(0) {
									v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))))
									if v27&int32(2) != 0 {
										v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
										if v30 != 0 {
											F_wolfSSL_Free(m, v30)
											mBase = m.M
											v32 = m.ExcPending
											if v32 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(0)
												v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4)))
												if v36 != 0 {
													v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 1))))
													if v37&int32(1) == int32(0) {
														F_wolfSSL_Free(m, v36)
														mBase = m.M
														v49 = m.ExcPending
														if v49 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = int32(0)
															v53 = int32(0)
															v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))))
															if v54&int32(1) == v53 {
																v72 = v53
																return v72
															} else {
																F_wolfSSL_Free(m, v11)
																mBase = m.M
																v60 = m.ExcPending
																if v60 != 0 {
																	return int32(0)
																} else {
																	return int32(0)
																}
															}
														}
													} else {
														v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4)))
														if v42 == int32(0) {
															F_wolfSSL_Free(m, v36)
															mBase = m.M
															v49 = m.ExcPending
															if v49 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = int32(0)
																v53 = int32(0)
																v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))))
																if v54&int32(1) == v53 {
																	v72 = v53
																	return v72
																} else {
																	F_wolfSSL_Free(m, v11)
																	mBase = m.M
																	v60 = m.ExcPending
																	if v60 != 0 {
																		return int32(0)
																	} else {
																		return int32(0)
																	}
																}
															}
														} else {
															F_wolfSSL_Free(m, v42)
															mBase = m.M
															v46 = m.ExcPending
															if v46 != 0 {
																return int32(0)
															} else {
																F_wolfSSL_Free(m, v36)
																mBase = m.M
																v49 = m.ExcPending
																if v49 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = int32(0)
																	v53 = int32(0)
																	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))))
																	if v54&int32(1) == v53 {
																		v72 = v53
																		return v72
																	} else {
																		F_wolfSSL_Free(m, v11)
																		mBase = m.M
																		v60 = m.ExcPending
																		if v60 != 0 {
																			return int32(0)
																		} else {
																			return int32(0)
																		}
																	}
																}
															}
														}
													}
												} else {
													v53 = int32(0)
													v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))))
													if v54&int32(1) == v53 {
														v72 = v53
														return v72
													} else {
														F_wolfSSL_Free(m, v11)
														mBase = m.M
														v60 = m.ExcPending
														if v60 != 0 {
															return int32(0)
														} else {
															return int32(0)
														}
													}
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(0)
											v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4)))
											if v36 != 0 {
												v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 1))))
												if v37&int32(1) == int32(0) {
													F_wolfSSL_Free(m, v36)
													mBase = m.M
													v49 = m.ExcPending
													if v49 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = int32(0)
														v53 = int32(0)
														v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))))
														if v54&int32(1) == v53 {
															v72 = v53
															return v72
														} else {
															F_wolfSSL_Free(m, v11)
															mBase = m.M
															v60 = m.ExcPending
															if v60 != 0 {
																return int32(0)
															} else {
																return int32(0)
															}
														}
													}
												} else {
													v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4)))
													if v42 == int32(0) {
														F_wolfSSL_Free(m, v36)
														mBase = m.M
														v49 = m.ExcPending
														if v49 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = int32(0)
															v53 = int32(0)
															v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))))
															if v54&int32(1) == v53 {
																v72 = v53
																return v72
															} else {
																F_wolfSSL_Free(m, v11)
																mBase = m.M
																v60 = m.ExcPending
																if v60 != 0 {
																	return int32(0)
																} else {
																	return int32(0)
																}
															}
														}
													} else {
														F_wolfSSL_Free(m, v42)
														mBase = m.M
														v46 = m.ExcPending
														if v46 != 0 {
															return int32(0)
														} else {
															F_wolfSSL_Free(m, v36)
															mBase = m.M
															v49 = m.ExcPending
															if v49 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = int32(0)
																v53 = int32(0)
																v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))))
																if v54&int32(1) == v53 {
																	v72 = v53
																	return v72
																} else {
																	F_wolfSSL_Free(m, v11)
																	mBase = m.M
																	v60 = m.ExcPending
																	if v60 != 0 {
																		return int32(0)
																	} else {
																		return int32(0)
																	}
																}
															}
														}
													}
												}
											} else {
												v53 = int32(0)
												v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))))
												if v54&int32(1) == v53 {
													v72 = v53
													return v72
												} else {
													F_wolfSSL_Free(m, v11)
													mBase = m.M
													v60 = m.ExcPending
													if v60 != 0 {
														return int32(0)
													} else {
														return int32(0)
													}
												}
											}
										}
									} else {
										v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4)))
										if v36 != 0 {
											v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 1))))
											if v37&int32(1) == int32(0) {
												F_wolfSSL_Free(m, v36)
												mBase = m.M
												v49 = m.ExcPending
												if v49 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = int32(0)
													v53 = int32(0)
													v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))))
													if v54&int32(1) == v53 {
														v72 = v53
														return v72
													} else {
														F_wolfSSL_Free(m, v11)
														mBase = m.M
														v60 = m.ExcPending
														if v60 != 0 {
															return int32(0)
														} else {
															return int32(0)
														}
													}
												}
											} else {
												v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4)))
												if v42 == int32(0) {
													F_wolfSSL_Free(m, v36)
													mBase = m.M
													v49 = m.ExcPending
													if v49 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = int32(0)
														v53 = int32(0)
														v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))))
														if v54&int32(1) == v53 {
															v72 = v53
															return v72
														} else {
															F_wolfSSL_Free(m, v11)
															mBase = m.M
															v60 = m.ExcPending
															if v60 != 0 {
																return int32(0)
															} else {
																return int32(0)
															}
														}
													}
												} else {
													F_wolfSSL_Free(m, v42)
													mBase = m.M
													v46 = m.ExcPending
													if v46 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_Free(m, v36)
														mBase = m.M
														v49 = m.ExcPending
														if v49 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = int32(0)
															v53 = int32(0)
															v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))))
															if v54&int32(1) == v53 {
																v72 = v53
																return v72
															} else {
																F_wolfSSL_Free(m, v11)
																mBase = m.M
																v60 = m.ExcPending
																if v60 != 0 {
																	return int32(0)
																} else {
																	return int32(0)
																}
															}
														}
													}
												}
											}
										} else {
											v53 = int32(0)
											v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))))
											if v54&int32(1) == v53 {
												v72 = v53
												return v72
											} else {
												F_wolfSSL_Free(m, v11)
												mBase = m.M
												v60 = m.ExcPending
												if v60 != 0 {
													return int32(0)
												} else {
													return int32(0)
												}
											}
										}
									}
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = int64(0)
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v11
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4))) = l2
									v72 = int32(1)
									return v72
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_GENERAL_NAME_type_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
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
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	switch v5 {
	case 0:
		v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v153 == int32(0) {
			return
		} else {
			v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
			if v156 == int32(0) {
				v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
				if v195 != 0 {
					F_wolfssl_asn1_type_free_value(m, v195)
					mBase = m.M
					v197 = m.ExcPending
					if v197 != 0 {
						return
					} else {
						F_wolfSSL_Free(m, v195)
						mBase = m.M
						v199 = m.ExcPending
						if v199 != 0 {
							return
						} else {
							v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v200 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
								return
							} else {
								v203 = v200
								F_wolfSSL_Free(m, v203)
								mBase = m.M
								v205 = m.ExcPending
								if v205 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
									return
								}
							}
						}
					}
				} else {
					v203 = v194
					F_wolfSSL_Free(m, v203)
					mBase = m.M
					v205 = m.ExcPending
					if v205 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						return
					}
				}
			} else {
				v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 72, 1))))
				if v159&int32(2) != 0 {
					v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4)))
					if v162 != 0 {
						F_wolfSSL_Free(m, v162)
						mBase = m.M
						v164 = m.ExcPending
						if v164 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4))) = int32(0)
							v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 68, 4)))
							if v168 != 0 {
								v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 32, 1))))
								if v169&int32(1) == int32(0) {
									F_wolfSSL_Free(m, v168)
									mBase = m.M
									v181 = m.ExcPending
									if v181 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 68, 4))) = int32(0)
										v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 72, 1))))
										if v185&int32(1) == int32(0) {
											v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
											if v195 != 0 {
												F_wolfssl_asn1_type_free_value(m, v195)
												mBase = m.M
												v197 = m.ExcPending
												if v197 != 0 {
													return
												} else {
													F_wolfSSL_Free(m, v195)
													mBase = m.M
													v199 = m.ExcPending
													if v199 != 0 {
														return
													} else {
														v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														if v200 == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
															return
														} else {
															v203 = v200
															F_wolfSSL_Free(m, v203)
															mBase = m.M
															v205 = m.ExcPending
															if v205 != 0 {
																return
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																return
															}
														}
													}
												}
											} else {
												v203 = v194
												F_wolfSSL_Free(m, v203)
												mBase = m.M
												v205 = m.ExcPending
												if v205 != 0 {
													return
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
													return
												}
											}
										} else {
											F_wolfSSL_Free(m, v156)
											mBase = m.M
											v191 = m.ExcPending
											if v191 != 0 {
												return
											} else {
												v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
												if v195 != 0 {
													F_wolfssl_asn1_type_free_value(m, v195)
													mBase = m.M
													v197 = m.ExcPending
													if v197 != 0 {
														return
													} else {
														F_wolfSSL_Free(m, v195)
														mBase = m.M
														v199 = m.ExcPending
														if v199 != 0 {
															return
														} else {
															v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															if v200 == int32(0) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																return
															} else {
																v203 = v200
																F_wolfSSL_Free(m, v203)
																mBase = m.M
																v205 = m.ExcPending
																if v205 != 0 {
																	return
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																	return
																}
															}
														}
													}
												} else {
													v203 = v194
													F_wolfSSL_Free(m, v203)
													mBase = m.M
													v205 = m.ExcPending
													if v205 != 0 {
														return
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
														return
													}
												}
											}
										}
									}
								} else {
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 24, 4)))
									if v174 == int32(0) {
										F_wolfSSL_Free(m, v168)
										mBase = m.M
										v181 = m.ExcPending
										if v181 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 68, 4))) = int32(0)
											v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 72, 1))))
											if v185&int32(1) == int32(0) {
												v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
												if v195 != 0 {
													F_wolfssl_asn1_type_free_value(m, v195)
													mBase = m.M
													v197 = m.ExcPending
													if v197 != 0 {
														return
													} else {
														F_wolfSSL_Free(m, v195)
														mBase = m.M
														v199 = m.ExcPending
														if v199 != 0 {
															return
														} else {
															v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															if v200 == int32(0) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																return
															} else {
																v203 = v200
																F_wolfSSL_Free(m, v203)
																mBase = m.M
																v205 = m.ExcPending
																if v205 != 0 {
																	return
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																	return
																}
															}
														}
													}
												} else {
													v203 = v194
													F_wolfSSL_Free(m, v203)
													mBase = m.M
													v205 = m.ExcPending
													if v205 != 0 {
														return
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
														return
													}
												}
											} else {
												F_wolfSSL_Free(m, v156)
												mBase = m.M
												v191 = m.ExcPending
												if v191 != 0 {
													return
												} else {
													v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
													if v195 != 0 {
														F_wolfssl_asn1_type_free_value(m, v195)
														mBase = m.M
														v197 = m.ExcPending
														if v197 != 0 {
															return
														} else {
															F_wolfSSL_Free(m, v195)
															mBase = m.M
															v199 = m.ExcPending
															if v199 != 0 {
																return
															} else {
																v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																if v200 == int32(0) {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																	return
																} else {
																	v203 = v200
																	F_wolfSSL_Free(m, v203)
																	mBase = m.M
																	v205 = m.ExcPending
																	if v205 != 0 {
																		return
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																		return
																	}
																}
															}
														}
													} else {
														v203 = v194
														F_wolfSSL_Free(m, v203)
														mBase = m.M
														v205 = m.ExcPending
														if v205 != 0 {
															return
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
															return
														}
													}
												}
											}
										}
									} else {
										F_wolfSSL_Free(m, v174)
										mBase = m.M
										v178 = m.ExcPending
										if v178 != 0 {
											return
										} else {
											F_wolfSSL_Free(m, v168)
											mBase = m.M
											v181 = m.ExcPending
											if v181 != 0 {
												return
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 68, 4))) = int32(0)
												v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 72, 1))))
												if v185&int32(1) == int32(0) {
													v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
													if v195 != 0 {
														F_wolfssl_asn1_type_free_value(m, v195)
														mBase = m.M
														v197 = m.ExcPending
														if v197 != 0 {
															return
														} else {
															F_wolfSSL_Free(m, v195)
															mBase = m.M
															v199 = m.ExcPending
															if v199 != 0 {
																return
															} else {
																v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																if v200 == int32(0) {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																	return
																} else {
																	v203 = v200
																	F_wolfSSL_Free(m, v203)
																	mBase = m.M
																	v205 = m.ExcPending
																	if v205 != 0 {
																		return
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																		return
																	}
																}
															}
														}
													} else {
														v203 = v194
														F_wolfSSL_Free(m, v203)
														mBase = m.M
														v205 = m.ExcPending
														if v205 != 0 {
															return
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
															return
														}
													}
												} else {
													F_wolfSSL_Free(m, v156)
													mBase = m.M
													v191 = m.ExcPending
													if v191 != 0 {
														return
													} else {
														v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
														if v195 != 0 {
															F_wolfssl_asn1_type_free_value(m, v195)
															mBase = m.M
															v197 = m.ExcPending
															if v197 != 0 {
																return
															} else {
																F_wolfSSL_Free(m, v195)
																mBase = m.M
																v199 = m.ExcPending
																if v199 != 0 {
																	return
																} else {
																	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																	if v200 == int32(0) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																		return
																	} else {
																		v203 = v200
																		F_wolfSSL_Free(m, v203)
																		mBase = m.M
																		v205 = m.ExcPending
																		if v205 != 0 {
																			return
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																			return
																		}
																	}
																}
															}
														} else {
															v203 = v194
															F_wolfSSL_Free(m, v203)
															mBase = m.M
															v205 = m.ExcPending
															if v205 != 0 {
																return
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																return
															}
														}
													}
												}
											}
										}
									}
								}
							} else {
								v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 72, 1))))
								if v185&int32(1) == int32(0) {
									v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
									if v195 != 0 {
										F_wolfssl_asn1_type_free_value(m, v195)
										mBase = m.M
										v197 = m.ExcPending
										if v197 != 0 {
											return
										} else {
											F_wolfSSL_Free(m, v195)
											mBase = m.M
											v199 = m.ExcPending
											if v199 != 0 {
												return
											} else {
												v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												if v200 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
													return
												} else {
													v203 = v200
													F_wolfSSL_Free(m, v203)
													mBase = m.M
													v205 = m.ExcPending
													if v205 != 0 {
														return
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
														return
													}
												}
											}
										}
									} else {
										v203 = v194
										F_wolfSSL_Free(m, v203)
										mBase = m.M
										v205 = m.ExcPending
										if v205 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
											return
										}
									}
								} else {
									F_wolfSSL_Free(m, v156)
									mBase = m.M
									v191 = m.ExcPending
									if v191 != 0 {
										return
									} else {
										v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
										if v195 != 0 {
											F_wolfssl_asn1_type_free_value(m, v195)
											mBase = m.M
											v197 = m.ExcPending
											if v197 != 0 {
												return
											} else {
												F_wolfSSL_Free(m, v195)
												mBase = m.M
												v199 = m.ExcPending
												if v199 != 0 {
													return
												} else {
													v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													if v200 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
														return
													} else {
														v203 = v200
														F_wolfSSL_Free(m, v203)
														mBase = m.M
														v205 = m.ExcPending
														if v205 != 0 {
															return
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
															return
														}
													}
												}
											}
										} else {
											v203 = v194
											F_wolfSSL_Free(m, v203)
											mBase = m.M
											v205 = m.ExcPending
											if v205 != 0 {
												return
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
												return
											}
										}
									}
								}
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4))) = int32(0)
						v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 68, 4)))
						if v168 != 0 {
							v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 32, 1))))
							if v169&int32(1) == int32(0) {
								F_wolfSSL_Free(m, v168)
								mBase = m.M
								v181 = m.ExcPending
								if v181 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 68, 4))) = int32(0)
									v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 72, 1))))
									if v185&int32(1) == int32(0) {
										v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
										if v195 != 0 {
											F_wolfssl_asn1_type_free_value(m, v195)
											mBase = m.M
											v197 = m.ExcPending
											if v197 != 0 {
												return
											} else {
												F_wolfSSL_Free(m, v195)
												mBase = m.M
												v199 = m.ExcPending
												if v199 != 0 {
													return
												} else {
													v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													if v200 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
														return
													} else {
														v203 = v200
														F_wolfSSL_Free(m, v203)
														mBase = m.M
														v205 = m.ExcPending
														if v205 != 0 {
															return
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
															return
														}
													}
												}
											}
										} else {
											v203 = v194
											F_wolfSSL_Free(m, v203)
											mBase = m.M
											v205 = m.ExcPending
											if v205 != 0 {
												return
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
												return
											}
										}
									} else {
										F_wolfSSL_Free(m, v156)
										mBase = m.M
										v191 = m.ExcPending
										if v191 != 0 {
											return
										} else {
											v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
											if v195 != 0 {
												F_wolfssl_asn1_type_free_value(m, v195)
												mBase = m.M
												v197 = m.ExcPending
												if v197 != 0 {
													return
												} else {
													F_wolfSSL_Free(m, v195)
													mBase = m.M
													v199 = m.ExcPending
													if v199 != 0 {
														return
													} else {
														v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														if v200 == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
															return
														} else {
															v203 = v200
															F_wolfSSL_Free(m, v203)
															mBase = m.M
															v205 = m.ExcPending
															if v205 != 0 {
																return
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																return
															}
														}
													}
												}
											} else {
												v203 = v194
												F_wolfSSL_Free(m, v203)
												mBase = m.M
												v205 = m.ExcPending
												if v205 != 0 {
													return
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
													return
												}
											}
										}
									}
								}
							} else {
								v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 24, 4)))
								if v174 == int32(0) {
									F_wolfSSL_Free(m, v168)
									mBase = m.M
									v181 = m.ExcPending
									if v181 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 68, 4))) = int32(0)
										v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 72, 1))))
										if v185&int32(1) == int32(0) {
											v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
											if v195 != 0 {
												F_wolfssl_asn1_type_free_value(m, v195)
												mBase = m.M
												v197 = m.ExcPending
												if v197 != 0 {
													return
												} else {
													F_wolfSSL_Free(m, v195)
													mBase = m.M
													v199 = m.ExcPending
													if v199 != 0 {
														return
													} else {
														v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														if v200 == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
															return
														} else {
															v203 = v200
															F_wolfSSL_Free(m, v203)
															mBase = m.M
															v205 = m.ExcPending
															if v205 != 0 {
																return
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																return
															}
														}
													}
												}
											} else {
												v203 = v194
												F_wolfSSL_Free(m, v203)
												mBase = m.M
												v205 = m.ExcPending
												if v205 != 0 {
													return
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
													return
												}
											}
										} else {
											F_wolfSSL_Free(m, v156)
											mBase = m.M
											v191 = m.ExcPending
											if v191 != 0 {
												return
											} else {
												v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
												if v195 != 0 {
													F_wolfssl_asn1_type_free_value(m, v195)
													mBase = m.M
													v197 = m.ExcPending
													if v197 != 0 {
														return
													} else {
														F_wolfSSL_Free(m, v195)
														mBase = m.M
														v199 = m.ExcPending
														if v199 != 0 {
															return
														} else {
															v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															if v200 == int32(0) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																return
															} else {
																v203 = v200
																F_wolfSSL_Free(m, v203)
																mBase = m.M
																v205 = m.ExcPending
																if v205 != 0 {
																	return
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																	return
																}
															}
														}
													}
												} else {
													v203 = v194
													F_wolfSSL_Free(m, v203)
													mBase = m.M
													v205 = m.ExcPending
													if v205 != 0 {
														return
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
														return
													}
												}
											}
										}
									}
								} else {
									F_wolfSSL_Free(m, v174)
									mBase = m.M
									v178 = m.ExcPending
									if v178 != 0 {
										return
									} else {
										F_wolfSSL_Free(m, v168)
										mBase = m.M
										v181 = m.ExcPending
										if v181 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 68, 4))) = int32(0)
											v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 72, 1))))
											if v185&int32(1) == int32(0) {
												v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
												if v195 != 0 {
													F_wolfssl_asn1_type_free_value(m, v195)
													mBase = m.M
													v197 = m.ExcPending
													if v197 != 0 {
														return
													} else {
														F_wolfSSL_Free(m, v195)
														mBase = m.M
														v199 = m.ExcPending
														if v199 != 0 {
															return
														} else {
															v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															if v200 == int32(0) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																return
															} else {
																v203 = v200
																F_wolfSSL_Free(m, v203)
																mBase = m.M
																v205 = m.ExcPending
																if v205 != 0 {
																	return
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																	return
																}
															}
														}
													}
												} else {
													v203 = v194
													F_wolfSSL_Free(m, v203)
													mBase = m.M
													v205 = m.ExcPending
													if v205 != 0 {
														return
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
														return
													}
												}
											} else {
												F_wolfSSL_Free(m, v156)
												mBase = m.M
												v191 = m.ExcPending
												if v191 != 0 {
													return
												} else {
													v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
													if v195 != 0 {
														F_wolfssl_asn1_type_free_value(m, v195)
														mBase = m.M
														v197 = m.ExcPending
														if v197 != 0 {
															return
														} else {
															F_wolfSSL_Free(m, v195)
															mBase = m.M
															v199 = m.ExcPending
															if v199 != 0 {
																return
															} else {
																v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																if v200 == int32(0) {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																	return
																} else {
																	v203 = v200
																	F_wolfSSL_Free(m, v203)
																	mBase = m.M
																	v205 = m.ExcPending
																	if v205 != 0 {
																		return
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																		return
																	}
																}
															}
														}
													} else {
														v203 = v194
														F_wolfSSL_Free(m, v203)
														mBase = m.M
														v205 = m.ExcPending
														if v205 != 0 {
															return
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
															return
														}
													}
												}
											}
										}
									}
								}
							}
						} else {
							v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 72, 1))))
							if v185&int32(1) == int32(0) {
								v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
								if v195 != 0 {
									F_wolfssl_asn1_type_free_value(m, v195)
									mBase = m.M
									v197 = m.ExcPending
									if v197 != 0 {
										return
									} else {
										F_wolfSSL_Free(m, v195)
										mBase = m.M
										v199 = m.ExcPending
										if v199 != 0 {
											return
										} else {
											v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											if v200 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
												return
											} else {
												v203 = v200
												F_wolfSSL_Free(m, v203)
												mBase = m.M
												v205 = m.ExcPending
												if v205 != 0 {
													return
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
													return
												}
											}
										}
									}
								} else {
									v203 = v194
									F_wolfSSL_Free(m, v203)
									mBase = m.M
									v205 = m.ExcPending
									if v205 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
										return
									}
								}
							} else {
								F_wolfSSL_Free(m, v156)
								mBase = m.M
								v191 = m.ExcPending
								if v191 != 0 {
									return
								} else {
									v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
									if v195 != 0 {
										F_wolfssl_asn1_type_free_value(m, v195)
										mBase = m.M
										v197 = m.ExcPending
										if v197 != 0 {
											return
										} else {
											F_wolfSSL_Free(m, v195)
											mBase = m.M
											v199 = m.ExcPending
											if v199 != 0 {
												return
											} else {
												v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												if v200 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
													return
												} else {
													v203 = v200
													F_wolfSSL_Free(m, v203)
													mBase = m.M
													v205 = m.ExcPending
													if v205 != 0 {
														return
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
														return
													}
												}
											}
										}
									} else {
										v203 = v194
										F_wolfSSL_Free(m, v203)
										mBase = m.M
										v205 = m.ExcPending
										if v205 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
											return
										}
									}
								}
							}
						}
					}
				} else {
					v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 68, 4)))
					if v168 != 0 {
						v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 32, 1))))
						if v169&int32(1) == int32(0) {
							F_wolfSSL_Free(m, v168)
							mBase = m.M
							v181 = m.ExcPending
							if v181 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 68, 4))) = int32(0)
								v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 72, 1))))
								if v185&int32(1) == int32(0) {
									v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
									if v195 != 0 {
										F_wolfssl_asn1_type_free_value(m, v195)
										mBase = m.M
										v197 = m.ExcPending
										if v197 != 0 {
											return
										} else {
											F_wolfSSL_Free(m, v195)
											mBase = m.M
											v199 = m.ExcPending
											if v199 != 0 {
												return
											} else {
												v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												if v200 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
													return
												} else {
													v203 = v200
													F_wolfSSL_Free(m, v203)
													mBase = m.M
													v205 = m.ExcPending
													if v205 != 0 {
														return
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
														return
													}
												}
											}
										}
									} else {
										v203 = v194
										F_wolfSSL_Free(m, v203)
										mBase = m.M
										v205 = m.ExcPending
										if v205 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
											return
										}
									}
								} else {
									F_wolfSSL_Free(m, v156)
									mBase = m.M
									v191 = m.ExcPending
									if v191 != 0 {
										return
									} else {
										v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
										if v195 != 0 {
											F_wolfssl_asn1_type_free_value(m, v195)
											mBase = m.M
											v197 = m.ExcPending
											if v197 != 0 {
												return
											} else {
												F_wolfSSL_Free(m, v195)
												mBase = m.M
												v199 = m.ExcPending
												if v199 != 0 {
													return
												} else {
													v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													if v200 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
														return
													} else {
														v203 = v200
														F_wolfSSL_Free(m, v203)
														mBase = m.M
														v205 = m.ExcPending
														if v205 != 0 {
															return
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
															return
														}
													}
												}
											}
										} else {
											v203 = v194
											F_wolfSSL_Free(m, v203)
											mBase = m.M
											v205 = m.ExcPending
											if v205 != 0 {
												return
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
												return
											}
										}
									}
								}
							}
						} else {
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 24, 4)))
							if v174 == int32(0) {
								F_wolfSSL_Free(m, v168)
								mBase = m.M
								v181 = m.ExcPending
								if v181 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 68, 4))) = int32(0)
									v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 72, 1))))
									if v185&int32(1) == int32(0) {
										v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
										if v195 != 0 {
											F_wolfssl_asn1_type_free_value(m, v195)
											mBase = m.M
											v197 = m.ExcPending
											if v197 != 0 {
												return
											} else {
												F_wolfSSL_Free(m, v195)
												mBase = m.M
												v199 = m.ExcPending
												if v199 != 0 {
													return
												} else {
													v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													if v200 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
														return
													} else {
														v203 = v200
														F_wolfSSL_Free(m, v203)
														mBase = m.M
														v205 = m.ExcPending
														if v205 != 0 {
															return
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
															return
														}
													}
												}
											}
										} else {
											v203 = v194
											F_wolfSSL_Free(m, v203)
											mBase = m.M
											v205 = m.ExcPending
											if v205 != 0 {
												return
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
												return
											}
										}
									} else {
										F_wolfSSL_Free(m, v156)
										mBase = m.M
										v191 = m.ExcPending
										if v191 != 0 {
											return
										} else {
											v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
											if v195 != 0 {
												F_wolfssl_asn1_type_free_value(m, v195)
												mBase = m.M
												v197 = m.ExcPending
												if v197 != 0 {
													return
												} else {
													F_wolfSSL_Free(m, v195)
													mBase = m.M
													v199 = m.ExcPending
													if v199 != 0 {
														return
													} else {
														v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														if v200 == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
															return
														} else {
															v203 = v200
															F_wolfSSL_Free(m, v203)
															mBase = m.M
															v205 = m.ExcPending
															if v205 != 0 {
																return
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																return
															}
														}
													}
												}
											} else {
												v203 = v194
												F_wolfSSL_Free(m, v203)
												mBase = m.M
												v205 = m.ExcPending
												if v205 != 0 {
													return
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
													return
												}
											}
										}
									}
								}
							} else {
								F_wolfSSL_Free(m, v174)
								mBase = m.M
								v178 = m.ExcPending
								if v178 != 0 {
									return
								} else {
									F_wolfSSL_Free(m, v168)
									mBase = m.M
									v181 = m.ExcPending
									if v181 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 68, 4))) = int32(0)
										v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 72, 1))))
										if v185&int32(1) == int32(0) {
											v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
											if v195 != 0 {
												F_wolfssl_asn1_type_free_value(m, v195)
												mBase = m.M
												v197 = m.ExcPending
												if v197 != 0 {
													return
												} else {
													F_wolfSSL_Free(m, v195)
													mBase = m.M
													v199 = m.ExcPending
													if v199 != 0 {
														return
													} else {
														v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														if v200 == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
															return
														} else {
															v203 = v200
															F_wolfSSL_Free(m, v203)
															mBase = m.M
															v205 = m.ExcPending
															if v205 != 0 {
																return
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																return
															}
														}
													}
												}
											} else {
												v203 = v194
												F_wolfSSL_Free(m, v203)
												mBase = m.M
												v205 = m.ExcPending
												if v205 != 0 {
													return
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
													return
												}
											}
										} else {
											F_wolfSSL_Free(m, v156)
											mBase = m.M
											v191 = m.ExcPending
											if v191 != 0 {
												return
											} else {
												v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
												if v195 != 0 {
													F_wolfssl_asn1_type_free_value(m, v195)
													mBase = m.M
													v197 = m.ExcPending
													if v197 != 0 {
														return
													} else {
														F_wolfSSL_Free(m, v195)
														mBase = m.M
														v199 = m.ExcPending
														if v199 != 0 {
															return
														} else {
															v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															if v200 == int32(0) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																return
															} else {
																v203 = v200
																F_wolfSSL_Free(m, v203)
																mBase = m.M
																v205 = m.ExcPending
																if v205 != 0 {
																	return
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
																	return
																}
															}
														}
													}
												} else {
													v203 = v194
													F_wolfSSL_Free(m, v203)
													mBase = m.M
													v205 = m.ExcPending
													if v205 != 0 {
														return
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
														return
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 72, 1))))
						if v185&int32(1) == int32(0) {
							v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
							if v195 != 0 {
								F_wolfssl_asn1_type_free_value(m, v195)
								mBase = m.M
								v197 = m.ExcPending
								if v197 != 0 {
									return
								} else {
									F_wolfSSL_Free(m, v195)
									mBase = m.M
									v199 = m.ExcPending
									if v199 != 0 {
										return
									} else {
										v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if v200 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
											return
										} else {
											v203 = v200
											F_wolfSSL_Free(m, v203)
											mBase = m.M
											v205 = m.ExcPending
											if v205 != 0 {
												return
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
												return
											}
										}
									}
								}
							} else {
								v203 = v194
								F_wolfSSL_Free(m, v203)
								mBase = m.M
								v205 = m.ExcPending
								if v205 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
									return
								}
							}
						} else {
							F_wolfSSL_Free(m, v156)
							mBase = m.M
							v191 = m.ExcPending
							if v191 != 0 {
								return
							} else {
								v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
								if v195 != 0 {
									F_wolfssl_asn1_type_free_value(m, v195)
									mBase = m.M
									v197 = m.ExcPending
									if v197 != 0 {
										return
									} else {
										F_wolfSSL_Free(m, v195)
										mBase = m.M
										v199 = m.ExcPending
										if v199 != 0 {
											return
										} else {
											v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											if v200 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
												return
											} else {
												v203 = v200
												F_wolfSSL_Free(m, v203)
												mBase = m.M
												v205 = m.ExcPending
												if v205 != 0 {
													return
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
													return
												}
											}
										}
									}
								} else {
									v203 = v194
									F_wolfSSL_Free(m, v203)
									mBase = m.M
									v205 = m.ExcPending
									if v205 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
										return
									}
								}
							}
						}
					}
				}
			}
		}
	case 1:
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v26 != 0 {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
			if v27 <= int32(0) {
				F_wolfSSL_Free(m, v26)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					return
				}
			} else {
				v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 1))))
				if v30&int32(1) == int32(0) {
					F_wolfSSL_Free(m, v26)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						return
					}
				} else {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4)))
					if v35 == int32(0) {
						F_wolfSSL_Free(m, v26)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							return
						}
					} else {
						F_wolfSSL_Free(m, v35)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return
						} else {
							F_wolfSSL_Free(m, v26)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
								return
							}
						}
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
			return
		}
	case 2:
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v46 != 0 {
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 64, 4)))
			if v47 <= int32(0) {
				F_wolfSSL_Free(m, v46)
				mBase = m.M
				v62 = m.ExcPending
				if v62 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					return
				}
			} else {
				v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 84, 1))))
				if v50&int32(1) == int32(0) {
					F_wolfSSL_Free(m, v46)
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						return
					}
				} else {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 76, 4)))
					if v55 == int32(0) {
						F_wolfSSL_Free(m, v46)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							return
						}
					} else {
						F_wolfSSL_Free(m, v55)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return
						} else {
							F_wolfSSL_Free(m, v46)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
								return
							}
						}
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
			return
		}
	default:
		return
	case 4:
		v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		F_FreeX509Name(m, v66)
		mBase = m.M
		v68 = m.ExcPending
		if v68 != 0 {
			return
		} else {
			if v66 != 0 {
				F_wolfSSL_Free(m, v66)
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					return
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
				return
			}
		}
	case 6:
		v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v73 != 0 {
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 64, 4)))
			if v74 <= int32(0) {
				F_wolfSSL_Free(m, v73)
				mBase = m.M
				v89 = m.ExcPending
				if v89 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					return
				}
			} else {
				v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 84, 1))))
				if v77&int32(1) == int32(0) {
					F_wolfSSL_Free(m, v73)
					mBase = m.M
					v89 = m.ExcPending
					if v89 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						return
					}
				} else {
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 76, 4)))
					if v82 == int32(0) {
						F_wolfSSL_Free(m, v73)
						mBase = m.M
						v89 = m.ExcPending
						if v89 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							return
						}
					} else {
						F_wolfSSL_Free(m, v82)
						mBase = m.M
						v86 = m.ExcPending
						if v86 != 0 {
							return
						} else {
							F_wolfSSL_Free(m, v73)
							mBase = m.M
							v89 = m.ExcPending
							if v89 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
								return
							}
						}
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
			return
		}
	case 7:
		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v93 != 0 {
			v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 64, 4)))
			if v94 <= int32(0) {
				F_wolfSSL_Free(m, v93)
				mBase = m.M
				v109 = m.ExcPending
				if v109 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					return
				}
			} else {
				v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 84, 1))))
				if v97&int32(1) == int32(0) {
					F_wolfSSL_Free(m, v93)
					mBase = m.M
					v109 = m.ExcPending
					if v109 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						return
					}
				} else {
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 76, 4)))
					if v102 == int32(0) {
						F_wolfSSL_Free(m, v93)
						mBase = m.M
						v109 = m.ExcPending
						if v109 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							return
						}
					} else {
						F_wolfSSL_Free(m, v102)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return
						} else {
							F_wolfSSL_Free(m, v93)
							mBase = m.M
							v109 = m.ExcPending
							if v109 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
								return
							}
						}
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
			return
		}
	case 8:
		v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v113 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
			return
		} else {
			v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 72, 1))))
			if v116&int32(2) != 0 {
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
				if v119 != 0 {
					F_wolfSSL_Free(m, v119)
					mBase = m.M
					v121 = m.ExcPending
					if v121 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4))) = int32(0)
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 68, 4)))
						if v125 != 0 {
							v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 1))))
							if v126&int32(1) == int32(0) {
								F_wolfSSL_Free(m, v125)
								mBase = m.M
								v138 = m.ExcPending
								if v138 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 68, 4))) = int32(0)
									v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 72, 1))))
									if v142&int32(1) == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
										return
									} else {
										F_wolfSSL_Free(m, v113)
										mBase = m.M
										v148 = m.ExcPending
										if v148 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
											return
										}
									}
								}
							} else {
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
								if v131 == int32(0) {
									F_wolfSSL_Free(m, v125)
									mBase = m.M
									v138 = m.ExcPending
									if v138 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 68, 4))) = int32(0)
										v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 72, 1))))
										if v142&int32(1) == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
											return
										} else {
											F_wolfSSL_Free(m, v113)
											mBase = m.M
											v148 = m.ExcPending
											if v148 != 0 {
												return
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
												return
											}
										}
									}
								} else {
									F_wolfSSL_Free(m, v131)
									mBase = m.M
									v135 = m.ExcPending
									if v135 != 0 {
										return
									} else {
										F_wolfSSL_Free(m, v125)
										mBase = m.M
										v138 = m.ExcPending
										if v138 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 68, 4))) = int32(0)
											v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 72, 1))))
											if v142&int32(1) == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
												return
											} else {
												F_wolfSSL_Free(m, v113)
												mBase = m.M
												v148 = m.ExcPending
												if v148 != 0 {
													return
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
													return
												}
											}
										}
									}
								}
							}
						} else {
							v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 72, 1))))
							if v142&int32(1) == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
								return
							} else {
								F_wolfSSL_Free(m, v113)
								mBase = m.M
								v148 = m.ExcPending
								if v148 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
									return
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4))) = int32(0)
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 68, 4)))
					if v125 != 0 {
						v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 1))))
						if v126&int32(1) == int32(0) {
							F_wolfSSL_Free(m, v125)
							mBase = m.M
							v138 = m.ExcPending
							if v138 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 68, 4))) = int32(0)
								v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 72, 1))))
								if v142&int32(1) == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
									return
								} else {
									F_wolfSSL_Free(m, v113)
									mBase = m.M
									v148 = m.ExcPending
									if v148 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
										return
									}
								}
							}
						} else {
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
							if v131 == int32(0) {
								F_wolfSSL_Free(m, v125)
								mBase = m.M
								v138 = m.ExcPending
								if v138 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 68, 4))) = int32(0)
									v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 72, 1))))
									if v142&int32(1) == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
										return
									} else {
										F_wolfSSL_Free(m, v113)
										mBase = m.M
										v148 = m.ExcPending
										if v148 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
											return
										}
									}
								}
							} else {
								F_wolfSSL_Free(m, v131)
								mBase = m.M
								v135 = m.ExcPending
								if v135 != 0 {
									return
								} else {
									F_wolfSSL_Free(m, v125)
									mBase = m.M
									v138 = m.ExcPending
									if v138 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 68, 4))) = int32(0)
										v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 72, 1))))
										if v142&int32(1) == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
											return
										} else {
											F_wolfSSL_Free(m, v113)
											mBase = m.M
											v148 = m.ExcPending
											if v148 != 0 {
												return
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
												return
											}
										}
									}
								}
							}
						}
					} else {
						v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 72, 1))))
						if v142&int32(1) == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							return
						} else {
							F_wolfSSL_Free(m, v113)
							mBase = m.M
							v148 = m.ExcPending
							if v148 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
								return
							}
						}
					}
				}
			} else {
				v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 68, 4)))
				if v125 != 0 {
					v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 1))))
					if v126&int32(1) == int32(0) {
						F_wolfSSL_Free(m, v125)
						mBase = m.M
						v138 = m.ExcPending
						if v138 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 68, 4))) = int32(0)
							v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 72, 1))))
							if v142&int32(1) == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
								return
							} else {
								F_wolfSSL_Free(m, v113)
								mBase = m.M
								v148 = m.ExcPending
								if v148 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
									return
								}
							}
						}
					} else {
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
						if v131 == int32(0) {
							F_wolfSSL_Free(m, v125)
							mBase = m.M
							v138 = m.ExcPending
							if v138 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 68, 4))) = int32(0)
								v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 72, 1))))
								if v142&int32(1) == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
									return
								} else {
									F_wolfSSL_Free(m, v113)
									mBase = m.M
									v148 = m.ExcPending
									if v148 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
										return
									}
								}
							}
						} else {
							F_wolfSSL_Free(m, v131)
							mBase = m.M
							v135 = m.ExcPending
							if v135 != 0 {
								return
							} else {
								F_wolfSSL_Free(m, v125)
								mBase = m.M
								v138 = m.ExcPending
								if v138 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 68, 4))) = int32(0)
									v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 72, 1))))
									if v142&int32(1) == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
										return
									} else {
										F_wolfSSL_Free(m, v113)
										mBase = m.M
										v148 = m.ExcPending
										if v148 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
											return
										}
									}
								}
							}
						}
					}
				} else {
					v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 72, 1))))
					if v142&int32(1) == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						return
					} else {
						F_wolfSSL_Free(m, v113)
						mBase = m.M
						v148 = m.ExcPending
						if v148 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							return
						}
					}
				}
			}
		}
	case 9:
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v6 != 0 {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 64, 4)))
			if v7 <= int32(0) {
				F_wolfSSL_Free(m, v6)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					return
				}
			} else {
				v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 84, 1))))
				if v10&int32(1) == int32(0) {
					F_wolfSSL_Free(m, v6)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						return
					}
				} else {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 76, 4)))
					if v15 == int32(0) {
						F_wolfSSL_Free(m, v6)
						mBase = m.M
						v22 = m.ExcPending
						if v22 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							return
						}
					} else {
						F_wolfSSL_Free(m, v15)
						mBase = m.M
						v19 = m.ExcPending
						if v19 != 0 {
							return
						} else {
							F_wolfSSL_Free(m, v6)
							mBase = m.M
							v22 = m.ExcPending
							if v22 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
								return
							}
						}
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
			return
		}
	}
}
