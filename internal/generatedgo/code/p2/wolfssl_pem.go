package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_PEM_read_X509_CRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F_wolfSSL_PEM_read_X509_ex(m, l0, l1, int32(5))
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_wolfSSL_PEM_read_X509_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v4
	if l0 == v4 {
		v92 = v4
		m.G0 = v10 + int32(16)
		return v92
	} else {
		v16 = F_ftell(m, l0)
		mBase = m.M
		if v16 < int32(0) {
			v92 = v4
			m.G0 = v10 + int32(16)
			return v92
		} else {
			v21 = F_fseek(m, l0, int32(0), int32(2))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				if v21 != 0 {
					v92 = v4
					m.G0 = v10 + int32(16)
					return v92
				} else {
					v25 = F_ftell(m, l0)
					mBase = m.M
					if v25 < int32(0) {
						v92 = v4
						m.G0 = v10 + int32(16)
						return v92
					} else {
						v29 = F_fseek(m, l0, v16, int32(0))
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							return int32(0)
						} else {
							if v29 != 0 {
								v92 = int32(0)
								m.G0 = v10 + int32(16)
								return v92
							} else {
								v31 = v25 - v16
								if base.Ui32(v31-int32(4194305)) < base.Ui32(int32(-4194304)) {
									v92 = int32(0)
									m.G0 = v10 + int32(16)
									return v92
								} else {
									v36 = F_wolfSSL_Malloc(m, v31)
									mBase = m.M
									v37 = m.ExcPending
									if v37 != 0 {
										return int32(0)
									} else {
										if v36 == int32(0) {
											v92 = int32(0)
											m.G0 = v10 + int32(16)
											return v92
										} else {
											v41 = F_fread(m, v36, int32(1), v31, l0)
											mBase = m.M
											v42 = m.ExcPending
											if v42 != 0 {
												return int32(0)
											} else {
												if v41 != v31 {
													F_wolfSSL_Free(m, v36)
													mBase = m.M
													v79 = m.ExcPending
													if v79 != 0 {
														return int32(0)
													} else {
														v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
														if v80 == int32(0) {
															v92 = int32(0)
															m.G0 = v10 + int32(16)
															return v92
														} else {
															F_FreeDer(m, v10+int32(12))
															mBase = m.M
															v86 = m.ExcPending
															if v86 != 0 {
																return int32(0)
															} else {
																v92 = int32(0)
																m.G0 = v10 + int32(16)
																return v92
															}
														}
													}
												} else {
													switch l2 {
													case 0:
														v45 = int32(0)
														v48 = F_loadX509orX509REQFromBuffer(m, v36, v31, int32(1), v45, v45, v45)
														mBase = m.M
														v49 = m.ExcPending
														if v49 != 0 {
															return int32(0)
														} else {
															v72 = v48
															if l1 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v72
															} else {
															}
															F_wolfSSL_Free(m, v36)
															mBase = m.M
															v75 = m.ExcPending
															if v75 != 0 {
																return int32(0)
															} else {
																v92 = v72
																m.G0 = v10 + int32(16)
																return v92
															}
														}
													default:
														F_wolfSSL_Free(m, v36)
														mBase = m.M
														v79 = m.ExcPending
														if v79 != 0 {
															return int32(0)
														} else {
															v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
															if v80 == int32(0) {
																v92 = int32(0)
																m.G0 = v10 + int32(16)
																return v92
															} else {
																F_FreeDer(m, v10+int32(12))
																mBase = m.M
																v86 = m.ExcPending
																if v86 != 0 {
																	return int32(0)
																} else {
																	v92 = int32(0)
																	m.G0 = v10 + int32(16)
																	return v92
																}
															}
														}
													case 5:
														v53 = int32(0)
														v56 = F_PemToDer(m, v36, v31, int32(5), v10+int32(12), v53, v53, v53)
														mBase = m.M
														v57 = m.ExcPending
														if v57 != 0 {
															return int32(0)
														} else {
															if v56 < int32(0) {
																F_wolfSSL_Free(m, v36)
																mBase = m.M
																v79 = m.ExcPending
																if v79 != 0 {
																	return int32(0)
																} else {
																	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
																	if v80 == int32(0) {
																		v92 = int32(0)
																		m.G0 = v10 + int32(16)
																		return v92
																	} else {
																		F_FreeDer(m, v10+int32(12))
																		mBase = m.M
																		v86 = m.ExcPending
																		if v86 != 0 {
																			return int32(0)
																		} else {
																			v92 = int32(0)
																			m.G0 = v10 + int32(16)
																			return v92
																		}
																	}
																}
															} else {
																v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
																v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
																v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
																v63 = F_wolfSSL_d2i_X509_CRL(m, l1, v61, v62)
																mBase = m.M
																v64 = m.ExcPending
																if v64 != 0 {
																	return int32(0)
																} else {
																	if v63 == int32(0) {
																		F_wolfSSL_Free(m, v36)
																		mBase = m.M
																		v79 = m.ExcPending
																		if v79 != 0 {
																			return int32(0)
																		} else {
																			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
																			if v80 == int32(0) {
																				v92 = int32(0)
																				m.G0 = v10 + int32(16)
																				return v92
																			} else {
																				F_FreeDer(m, v10+int32(12))
																				mBase = m.M
																				v86 = m.ExcPending
																				if v86 != 0 {
																					return int32(0)
																				} else {
																					v92 = int32(0)
																					m.G0 = v10 + int32(16)
																					return v92
																				}
																			}
																		}
																	} else {
																		F_FreeDer(m, v10+int32(12))
																		mBase = m.M
																		v70 = m.ExcPending
																		if v70 != 0 {
																			return int32(0)
																		} else {
																			v72 = v63
																			if l1 != 0 {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v72
																			} else {
																			}
																			F_wolfSSL_Free(m, v36)
																			mBase = m.M
																			v75 = m.ExcPending
																			if v75 != 0 {
																				return int32(0)
																			} else {
																				v92 = v72
																				m.G0 = v10 + int32(16)
																				return v92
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
	}
}
func F_wolfSSL_PEM_write_ECPrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v12
	if l0 == v12 {
		v46 = v12
		m.G0 = v10 + int32(16)
		return v46
	} else {
		if l1 == int32(0) {
			v46 = v12
			m.G0 = v10 + int32(16)
			return v46
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if v21 == int32(0) {
				v46 = v12
				m.G0 = v10 + int32(16)
				return v46
			} else {
				v28 = F_wolfSSL_PEM_write_mem_ECPrivateKey(m, l1, l2, l3, l4, v10+int32(12), v10+int32(8))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					if v28 != 0 {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						v35 = F_fwrite(m, v32, int32(1), v34, l0)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							v40 = base.B2i32(v35 == v34)
							if v32 == int32(0) {
								v46 = v40
								m.G0 = v10 + int32(16)
								return v46
							} else {
								F_wolfSSL_Free(m, v32)
								mBase = m.M
								v44 = m.ExcPending
								if v44 != 0 {
									return int32(0)
								} else {
									v46 = v40
									m.G0 = v10 + int32(16)
									return v46
								}
							}
						}
					} else {
						v40 = int32(0)
						if v32 == int32(0) {
							v46 = v40
							m.G0 = v10 + int32(16)
							return v46
						} else {
							F_wolfSSL_Free(m, v32)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return int32(0)
							} else {
								v46 = v40
								m.G0 = v10 + int32(16)
								return v46
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_PEM_write_mem_ECPrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	v7 = int32(0)
	if l0 == v7 {
		v184 = v7
		return v184
	} else {
		if l4 == int32(0) {
			v184 = v7
			return v184
		} else {
			if l5 == int32(0) {
				v184 = v7
				return v184
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v16 == int32(0) {
					v184 = v7
					return v184
				} else {
					v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
					if v19&int32(1) != 0 {
						v137 = v16
						v138 = int32(0)
						if v137 == v138 {
							v146 = v138
						} else {
							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 16, 4)))
							if v141 == int32(0) {
								v146 = v138
							} else {
								v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
								v146 = v144
							}
						}
						v150 = v146<<(uint(int32(2))%32) + int32(16)
						v151 = F_wolfSSL_Malloc(m, v150)
						mBase = m.M
						v154 = m.ExcPending
						if v154 != 0 {
							return int32(0)
						} else {
							if v151 == int32(0) {
								v184 = v7
								return v184
							} else {
								v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v159 = m.G0
								v160 = int32(16)
								v161 = v159 - v160
								m.G0 = v161
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 12, 4))) = v150
								v166 = int32(1)
								v168 = F_wc_BuildEccKeyDer(m, v157, v151, v161+int32(12), v166, v166)
								mBase = m.M
								m.G0 = v161 + v160
								if v168 < int32(0) {
									F_wolfSSL_Free(m, v151)
									mBase = m.M
									v175 = m.ExcPending
									if v175 != 0 {
										return int32(0)
									} else {
										v184 = int32(0)
										return v184
									}
								} else {
									v178 = F_der_to_enc_pem_alloc(m, v151, v168, l1, l2, l3, int32(7), l4, l5)
									mBase = m.M
									v179 = m.ExcPending
									if v179 != 0 {
										return int32(0)
									} else {
										if v178 != 0 {
											v184 = int32(1)
										} else {
											v184 = int32(0)
										}
										return v184
									}
								}
							}
						}
					} else {
						v22 = int32(0)
						v28 = int32(-1)
						if l0 == v22 {
							v132 = v28
						} else {
							v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v31 == int32(0) {
								v132 = v28
							} else {
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if v34 == int32(0) {
									v132 = v28
								} else {
									v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
									if v37 < int32(0) {
										v121 = v28
										v122 = v22
									} else {
										v40 = F_wc_ecc_is_valid_idx(m, v37)
										mBase = m.M
										if v40 == int32(0) {
											v121 = v28
											v122 = v22
										} else {
											v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v44
											v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4))) = v46*int32(52) + int32(18535264)
											v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											if v52 != 0 {
												v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4)))
												if v53 == int32(0) {
													v121 = v28
													v122 = v22
												} else {
													v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
													if v56 != 0 {
														v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
														if v57 == int32(0) {
															v82 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v82)
															v121 = v28
															v122 = v22
														} else {
															v60 = F_sp_copy(m, v57, v53)
															mBase = m.M
															if v60 != 0 {
																v82 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v82)
																v121 = v28
																v122 = v22
															} else {
																v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
																if v62 != 0 {
																	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
																	if v63 == int32(0) {
																		v82 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v82)
																		v121 = v28
																		v122 = v22
																	} else {
																		v68 = F_sp_copy(m, v63, v53+int32(2060))
																		mBase = m.M
																		if v68 != 0 {
																			v82 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v82)
																			v121 = v28
																			v122 = v22
																		} else {
																			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
																			if v70 == int32(0) {
																				v85 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v85)
																				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
																				v91 = F_wc_ecc_copy_point(m, v88, v31+int32(24))
																				mBase = m.M
																				if v91 != 0 {
																					v121 = v28
																					v122 = v22
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(1)
																					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																					if v96 == int32(0) {
																						v116 = int32(1)
																						v121 = v116
																						v122 = v116
																					} else {
																						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
																						if v99 == int32(0) {
																							v121 = v28
																							v122 = v22
																						} else {
																							v103 = v31 + int32(6208)
																							v104 = F_sp_copy(m, v99, v103)
																							mBase = m.M
																							if v104 != 0 {
																								v121 = v28
																								v122 = v22
																							} else {
																								v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
																								if v105 == int32(0) {
																									v116 = int32(1)
																									v121 = v116
																									v122 = v116
																								} else {
																									if v52 != 0 {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(2)
																										v116 = int32(1)
																										v121 = v116
																										v122 = v116
																									} else {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(3)
																										v112 = int32(1)
																										v121 = v112
																										v122 = v112
																									}
																								}
																							}
																						}
																					}
																				}
																			} else {
																				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
																				if v73 == int32(0) {
																					v82 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v82)
																					v121 = v28
																					v122 = v22
																				} else {
																					v78 = F_sp_copy(m, v73, v53+int32(4120))
																					mBase = m.M
																					if v78 == int32(0) {
																						v85 = int32(1)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v85)
																						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
																						v91 = F_wc_ecc_copy_point(m, v88, v31+int32(24))
																						mBase = m.M
																						if v91 != 0 {
																							v121 = v28
																							v122 = v22
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(1)
																							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																							if v96 == int32(0) {
																								v116 = int32(1)
																								v121 = v116
																								v122 = v116
																							} else {
																								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
																								if v99 == int32(0) {
																									v121 = v28
																									v122 = v22
																								} else {
																									v103 = v31 + int32(6208)
																									v104 = F_sp_copy(m, v99, v103)
																									mBase = m.M
																									if v104 != 0 {
																										v121 = v28
																										v122 = v22
																									} else {
																										v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
																										if v105 == int32(0) {
																											v116 = int32(1)
																											v121 = v116
																											v122 = v116
																										} else {
																											if v52 != 0 {
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(2)
																												v116 = int32(1)
																												v121 = v116
																												v122 = v116
																											} else {
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(3)
																												v112 = int32(1)
																												v121 = v112
																												v122 = v112
																											}
																										}
																									}
																								}
																							}
																						}
																					} else {
																						v82 = int32(0)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v82)
																						v121 = v28
																						v122 = v22
																					}
																				}
																			}
																		}
																	}
																} else {
																	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
																	if v70 == int32(0) {
																		v85 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v85)
																		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
																		v91 = F_wc_ecc_copy_point(m, v88, v31+int32(24))
																		mBase = m.M
																		if v91 != 0 {
																			v121 = v28
																			v122 = v22
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(1)
																			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																			if v96 == int32(0) {
																				v116 = int32(1)
																				v121 = v116
																				v122 = v116
																			} else {
																				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
																				if v99 == int32(0) {
																					v121 = v28
																					v122 = v22
																				} else {
																					v103 = v31 + int32(6208)
																					v104 = F_sp_copy(m, v99, v103)
																					mBase = m.M
																					if v104 != 0 {
																						v121 = v28
																						v122 = v22
																					} else {
																						v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
																						if v105 == int32(0) {
																							v116 = int32(1)
																							v121 = v116
																							v122 = v116
																						} else {
																							if v52 != 0 {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(2)
																								v116 = int32(1)
																								v121 = v116
																								v122 = v116
																							} else {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(3)
																								v112 = int32(1)
																								v121 = v112
																								v122 = v112
																							}
																						}
																					}
																				}
																			}
																		}
																	} else {
																		v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
																		if v73 == int32(0) {
																			v82 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v82)
																			v121 = v28
																			v122 = v22
																		} else {
																			v78 = F_sp_copy(m, v73, v53+int32(4120))
																			mBase = m.M
																			if v78 == int32(0) {
																				v85 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v85)
																				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
																				v91 = F_wc_ecc_copy_point(m, v88, v31+int32(24))
																				mBase = m.M
																				if v91 != 0 {
																					v121 = v28
																					v122 = v22
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(1)
																					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																					if v96 == int32(0) {
																						v116 = int32(1)
																						v121 = v116
																						v122 = v116
																					} else {
																						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
																						if v99 == int32(0) {
																							v121 = v28
																							v122 = v22
																						} else {
																							v103 = v31 + int32(6208)
																							v104 = F_sp_copy(m, v99, v103)
																							mBase = m.M
																							if v104 != 0 {
																								v121 = v28
																								v122 = v22
																							} else {
																								v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
																								if v105 == int32(0) {
																									v116 = int32(1)
																									v121 = v116
																									v122 = v116
																								} else {
																									if v52 != 0 {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(2)
																										v116 = int32(1)
																										v121 = v116
																										v122 = v116
																									} else {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(3)
																										v112 = int32(1)
																										v121 = v112
																										v122 = v112
																									}
																								}
																							}
																						}
																					}
																				}
																			} else {
																				v82 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v82)
																				v121 = v28
																				v122 = v22
																			}
																		}
																	}
																}
															}
														}
													} else {
														v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
														if v62 != 0 {
															v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
															if v63 == int32(0) {
																v82 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v82)
																v121 = v28
																v122 = v22
															} else {
																v68 = F_sp_copy(m, v63, v53+int32(2060))
																mBase = m.M
																if v68 != 0 {
																	v82 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v82)
																	v121 = v28
																	v122 = v22
																} else {
																	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
																	if v70 == int32(0) {
																		v85 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v85)
																		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
																		v91 = F_wc_ecc_copy_point(m, v88, v31+int32(24))
																		mBase = m.M
																		if v91 != 0 {
																			v121 = v28
																			v122 = v22
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(1)
																			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																			if v96 == int32(0) {
																				v116 = int32(1)
																				v121 = v116
																				v122 = v116
																			} else {
																				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
																				if v99 == int32(0) {
																					v121 = v28
																					v122 = v22
																				} else {
																					v103 = v31 + int32(6208)
																					v104 = F_sp_copy(m, v99, v103)
																					mBase = m.M
																					if v104 != 0 {
																						v121 = v28
																						v122 = v22
																					} else {
																						v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
																						if v105 == int32(0) {
																							v116 = int32(1)
																							v121 = v116
																							v122 = v116
																						} else {
																							if v52 != 0 {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(2)
																								v116 = int32(1)
																								v121 = v116
																								v122 = v116
																							} else {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(3)
																								v112 = int32(1)
																								v121 = v112
																								v122 = v112
																							}
																						}
																					}
																				}
																			}
																		}
																	} else {
																		v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
																		if v73 == int32(0) {
																			v82 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v82)
																			v121 = v28
																			v122 = v22
																		} else {
																			v78 = F_sp_copy(m, v73, v53+int32(4120))
																			mBase = m.M
																			if v78 == int32(0) {
																				v85 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v85)
																				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
																				v91 = F_wc_ecc_copy_point(m, v88, v31+int32(24))
																				mBase = m.M
																				if v91 != 0 {
																					v121 = v28
																					v122 = v22
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(1)
																					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																					if v96 == int32(0) {
																						v116 = int32(1)
																						v121 = v116
																						v122 = v116
																					} else {
																						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
																						if v99 == int32(0) {
																							v121 = v28
																							v122 = v22
																						} else {
																							v103 = v31 + int32(6208)
																							v104 = F_sp_copy(m, v99, v103)
																							mBase = m.M
																							if v104 != 0 {
																								v121 = v28
																								v122 = v22
																							} else {
																								v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
																								if v105 == int32(0) {
																									v116 = int32(1)
																									v121 = v116
																									v122 = v116
																								} else {
																									if v52 != 0 {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(2)
																										v116 = int32(1)
																										v121 = v116
																										v122 = v116
																									} else {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(3)
																										v112 = int32(1)
																										v121 = v112
																										v122 = v112
																									}
																								}
																							}
																						}
																					}
																				}
																			} else {
																				v82 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v82)
																				v121 = v28
																				v122 = v22
																			}
																		}
																	}
																}
															}
														} else {
															v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
															if v70 == int32(0) {
																v85 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v85)
																v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
																v91 = F_wc_ecc_copy_point(m, v88, v31+int32(24))
																mBase = m.M
																if v91 != 0 {
																	v121 = v28
																	v122 = v22
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(1)
																	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																	if v96 == int32(0) {
																		v116 = int32(1)
																		v121 = v116
																		v122 = v116
																	} else {
																		v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
																		if v99 == int32(0) {
																			v121 = v28
																			v122 = v22
																		} else {
																			v103 = v31 + int32(6208)
																			v104 = F_sp_copy(m, v99, v103)
																			mBase = m.M
																			if v104 != 0 {
																				v121 = v28
																				v122 = v22
																			} else {
																				v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
																				if v105 == int32(0) {
																					v116 = int32(1)
																					v121 = v116
																					v122 = v116
																				} else {
																					if v52 != 0 {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(2)
																						v116 = int32(1)
																						v121 = v116
																						v122 = v116
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(3)
																						v112 = int32(1)
																						v121 = v112
																						v122 = v112
																					}
																				}
																			}
																		}
																	}
																}
															} else {
																v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
																if v73 == int32(0) {
																	v82 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v82)
																	v121 = v28
																	v122 = v22
																} else {
																	v78 = F_sp_copy(m, v73, v53+int32(4120))
																	mBase = m.M
																	if v78 == int32(0) {
																		v85 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v85)
																		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
																		v91 = F_wc_ecc_copy_point(m, v88, v31+int32(24))
																		mBase = m.M
																		if v91 != 0 {
																			v121 = v28
																			v122 = v22
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(1)
																			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																			if v96 == int32(0) {
																				v116 = int32(1)
																				v121 = v116
																				v122 = v116
																			} else {
																				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
																				if v99 == int32(0) {
																					v121 = v28
																					v122 = v22
																				} else {
																					v103 = v31 + int32(6208)
																					v104 = F_sp_copy(m, v99, v103)
																					mBase = m.M
																					if v104 != 0 {
																						v121 = v28
																						v122 = v22
																					} else {
																						v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
																						if v105 == int32(0) {
																							v116 = int32(1)
																							v121 = v116
																							v122 = v116
																						} else {
																							if v52 != 0 {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(2)
																								v116 = int32(1)
																								v121 = v116
																								v122 = v116
																							} else {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(3)
																								v112 = int32(1)
																								v121 = v112
																								v122 = v112
																							}
																						}
																					}
																				}
																			}
																		}
																	} else {
																		v82 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 1))) = uint8(v82)
																		v121 = v28
																		v122 = v22
																	}
																}
															}
														}
													}
												}
											} else {
												v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												if v96 == int32(0) {
													v116 = int32(1)
													v121 = v116
													v122 = v116
												} else {
													v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
													if v99 == int32(0) {
														v121 = v28
														v122 = v22
													} else {
														v103 = v31 + int32(6208)
														v104 = F_sp_copy(m, v99, v103)
														mBase = m.M
														if v104 != 0 {
															v121 = v28
															v122 = v22
														} else {
															v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
															if v105 == int32(0) {
																v116 = int32(1)
																v121 = v116
																v122 = v116
															} else {
																if v52 != 0 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(2)
																	v116 = int32(1)
																	v121 = v116
																	v122 = v116
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(3)
																	v112 = int32(1)
																	v121 = v112
																	v122 = v112
																}
															}
														}
													}
												}
											}
										}
									}
									v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
									v126 = v123&int32(254) | v122
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v126)
									v132 = v121
								}
							}
						}
						if v132 != int32(1) {
							v184 = v7
							return v184
						} else {
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v137 = v136
							v138 = int32(0)
							if v137 == v138 {
								v146 = v138
							} else {
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 16, 4)))
								if v141 == int32(0) {
									v146 = v138
								} else {
									v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
									v146 = v144
								}
							}
							v150 = v146<<(uint(int32(2))%32) + int32(16)
							v151 = F_wolfSSL_Malloc(m, v150)
							mBase = m.M
							v154 = m.ExcPending
							if v154 != 0 {
								return int32(0)
							} else {
								if v151 == int32(0) {
									v184 = v7
									return v184
								} else {
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									v159 = m.G0
									v160 = int32(16)
									v161 = v159 - v160
									m.G0 = v161
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 12, 4))) = v150
									v166 = int32(1)
									v168 = F_wc_BuildEccKeyDer(m, v157, v151, v161+int32(12), v166, v166)
									mBase = m.M
									m.G0 = v161 + v160
									if v168 < int32(0) {
										F_wolfSSL_Free(m, v151)
										mBase = m.M
										v175 = m.ExcPending
										if v175 != 0 {
											return int32(0)
										} else {
											v184 = int32(0)
											return v184
										}
									} else {
										v178 = F_der_to_enc_pem_alloc(m, v151, v168, l1, l2, l3, int32(7), l4, l5)
										mBase = m.M
										v179 = m.ExcPending
										if v179 != 0 {
											return int32(0)
										} else {
											if v178 != 0 {
												v184 = int32(1)
											} else {
												v184 = int32(0)
											}
											return v184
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
