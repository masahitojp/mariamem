package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ASN1_BIT_STRING_get_bit(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	v3 = int32(0)
	if l0 == v3 {
		return int32(0)
	} else {
		if l1 < int32(0) {
			v28 = v3
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v11 == int32(0) {
				v28 = v3
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v16 = int32(base.Ui32(l1) >> (uint(int32(3)) % 32))
				if v14 <= v16 {
					v28 = v3
				} else {
					v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v11)), 0, 1))))
					v20 = int32(7)
					v28 = int32(base.Ui32(v19<<(uint(l1&v20)%32)&int32(128)) >> (uint(v20) % 32))
				}
			}
		}
		return v28
	}
}
func F_wolfSSL_ASN1_BIT_STRING_set_bit(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v76 int32
	_ = v76
	v4 = int32(0)
	if l0 == v4 {
		v76 = v4
		return v76
	} else {
		if l1 < int32(0) {
			v76 = v4
			return v76
		} else {
			if base.Ui32(int32(1)) < base.Ui32(l2) {
				v76 = v4
				return v76
			} else {
				v16 = int32(base.Ui32(l1) >> (uint(int32(3)) % 32))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if l2 == int32(0) {
					if v17 <= v16 {
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v49 = v48 + v16
						v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
						v54 = int32(base.Ui32(int32(128)) >> (uint(l1&int32(7)) % 32))
						v57 = v50 & (v54 ^ int32(-1))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v57)
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v60 = v59 + v16
						v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
						v65 = v61 | v54&(int32(0)-l2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))) = uint8(v65)
					}
					v76 = int32(1)
					return v76
				} else {
					if v16 < v17 {
						if v17 <= v16 {
						} else {
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v49 = v48 + v16
							v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
							v54 = int32(base.Ui32(int32(128)) >> (uint(l1&int32(7)) % 32))
							v57 = v50 & (v54 ^ int32(-1))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v57)
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v60 = v59 + v16
							v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
							v65 = v61 | v54&(int32(0)-l2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))) = uint8(v65)
						}
						v76 = int32(1)
						return v76
					} else {
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v23 = v16 + int32(1)
						v24 = F_wolfSSL_Realloc(m, v21, v23)
						mBase = m.M
						v27 = m.ExcPending
						if v27 != 0 {
							return int32(0)
						} else {
							if v24 == int32(0) {
								return int32(0)
							} else {
								v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if v16 < v32 {
								} else {
									v34 = v23 - v32
									if v34 == int32(0) {
									} else {
										base.MemoryFill(m, v24+v32, int32(0), v34)
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v23
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v24
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v49 = v48 + v16
								v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
								v54 = int32(base.Ui32(int32(128)) >> (uint(l1&int32(7)) % 32))
								v57 = v50 & (v54 ^ int32(-1))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v57)
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v60 = v59 + v16
								v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
								v65 = v61 | v54&(int32(0)-l2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))) = uint8(v65)
								v76 = int32(1)
								return v76
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_ASN1_GENERALIZEDTIME_print(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	v6 = int32(-173)
	if l0 == int32(0) {
		v105 = v6
		return v105
	} else {
		if l1 == int32(0) {
			v105 = v6
			return v105
		} else {
			v11 = int32(0)
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			if v12 != int32(24) {
				v105 = v11
				return v105
			} else {
				v18 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(5))), 0, 1))))
				v19 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
				v22 = v18 + v19*int32(10)
				if base.Ui32(v22-int32(529)) < base.Ui32(int32(12)) {
					v34 = v22<<(uint(int32(2))%32) + int32(15927404)
				} else {
					v34 = int32(8795270)
				}
				v36 = F_wolfSSL_BIO_write(m, l0, v34, int32(3))
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					if v36 != int32(3) {
						v105 = v11
						return v105
					} else {
						v44 = F_wolfSSL_BIO_write(m, l0, int32(8931046), int32(1))
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return int32(0)
						} else {
							if v44 != int32(1) {
								v105 = v11
								return v105
							} else {
								v51 = F_wolfSSL_BIO_write(m, l0, l1+int32(6), int32(2))
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return int32(0)
								} else {
									if v51 != int32(2) {
										v105 = v11
										return v105
									} else {
										v57 = F_wolfSSL_BIO_write(m, l0, int32(8931046), int32(1))
										mBase = m.M
										v58 = m.ExcPending
										if v58 != 0 {
											return int32(0)
										} else {
											if v57 != int32(1) {
												v105 = v11
												return v105
											} else {
												v64 = F_wolfSSL_BIO_write(m, l0, l1+int32(8), int32(2))
												mBase = m.M
												v65 = m.ExcPending
												if v65 != 0 {
													return int32(0)
												} else {
													if v64 != int32(2) {
														v105 = v11
														return v105
													} else {
														v70 = F_wolfSSL_BIO_write(m, l0, int32(8809481), int32(1))
														mBase = m.M
														v71 = m.ExcPending
														if v71 != 0 {
															return int32(0)
														} else {
															if v70 != int32(1) {
																v105 = v11
																return v105
															} else {
																v77 = F_wolfSSL_BIO_write(m, l0, l1+int32(10), int32(2))
																mBase = m.M
																v78 = m.ExcPending
																if v78 != 0 {
																	return int32(0)
																} else {
																	if v77 != int32(2) {
																		v105 = v11
																		return v105
																	} else {
																		v83 = F_wolfSSL_BIO_write(m, l0, int32(8809481), int32(1))
																		mBase = m.M
																		v84 = m.ExcPending
																		if v84 != 0 {
																			return int32(0)
																		} else {
																			if v83 != int32(1) {
																				v105 = v11
																				return v105
																			} else {
																				v90 = F_wolfSSL_BIO_write(m, l0, l1+int32(12), int32(2))
																				mBase = m.M
																				v91 = m.ExcPending
																				if v91 != 0 {
																					return int32(0)
																				} else {
																					if v90 != int32(2) {
																						v105 = v11
																						return v105
																					} else {
																						v96 = F_wolfSSL_BIO_write(m, l0, int32(8931046), int32(1))
																						mBase = m.M
																						v97 = m.ExcPending
																						if v97 != 0 {
																							return int32(0)
																						} else {
																							if v96 != int32(1) {
																								v105 = v11
																								return v105
																							} else {
																								v101 = F_wolfSSL_BIO_write(m, l0, l1, int32(4))
																								mBase = m.M
																								v102 = m.ExcPending
																								if v102 != 0 {
																									return int32(0)
																								} else {
																									v105 = base.B2i32(v101 == int32(4))
																									return v105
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
				}
			}
		}
	}
}
func F_wolfSSL_ASN1_OBJECT_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	v3 = F_wolfSSL_Malloc(m, int32(176))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			base.MemoryFill(m, v3, int32(0), int32(176))
			v10 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 72, 1))) = uint8(v10)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 168, 4))) = v3 + int32(80)
		} else {
		}
		return v3
	}
}
func F_wolfSSL_ASN1_TIME_print(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v31 int32
	_ = v31
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	if l0 == v3 {
		v44 = v3
		m.G0 = v8 + int32(32)
		return v44
	} else {
		if l1 == int32(0) {
			v44 = v3
			m.G0 = v8 + int32(32)
			return v44
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			if v14 <= int32(25) {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
				v20 = F_GetTimeString(m, l1, v18, v8, int32(25), v14)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					if v20 != 0 {
						v36 = int32(1)
					} else {
						v25 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v25)
						v28 = int32(15930088)
						v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15930088, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v29
						v31 = int32(8)
						v32, v32__h = base.Simd_p_fx119(m, v28, v31, v8)
						v36 = v25
					}
					v38 = F_strlen(m, v8)
					mBase = m.M
					v39 = F_wolfSSL_BIO_write(m, l0, v8, v38)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						if v39 == v38 {
							v42 = v36
						} else {
							v42 = int32(0)
						}
						v44 = v42
						m.G0 = v8 + int32(32)
						return v44
					}
				}
			} else {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v25)
				v28 = int32(15930088)
				v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15930088, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v29
				v31 = int32(8)
				v32, v32__h = base.Simd_p_fx119(m, v28, v31, v8)
				v36 = v25
				v38 = F_strlen(m, v8)
				mBase = m.M
				v39 = F_wolfSSL_BIO_write(m, l0, v8, v38)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					if v39 == v38 {
						v42 = v36
					} else {
						v42 = int32(0)
					}
					v44 = v42
					m.G0 = v8 + int32(32)
					return v44
				}
			}
		}
	}
}
func F_wolfSSL_ASN1_TIME_to_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v4 = int32(0)
	if l0 == v4 {
		v21 = v4
		return v21
	} else {
		if l1 == int32(0) {
			v21 = v4
			return v21
		} else {
			if l2 < int32(5) {
				v21 = v4
				return v21
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				if l2 < v12 {
					v21 = v4
					return v21
				} else {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					v16 = F_GetTimeString(m, l0, v15, l1, l2, v12)
					mBase = m.M
					v19 = m.ExcPending
					if v19 != 0 {
						return int32(0)
					} else {
						if v16 != 0 {
							v20 = l1
						} else {
							v20 = int32(0)
						}
						v21 = v20
						return v21
					}
				}
			}
		}
	}
}
func F_wolfSSL_ASN1_tag2str(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	if l0&int32(-9) == int32(258) {
		v8 = l0 & int32(10)
	} else {
		v8 = l0
	}
	if base.Ui32(int32(30)) < base.Ui32(v8) {
		return int32(8875811)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8<<(uint(int32(2))%32)+int32(18526912))), 0, 4)))
		return v17
	}
}
