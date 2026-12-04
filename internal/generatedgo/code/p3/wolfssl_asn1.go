package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ASN1_STRING_data(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
		return v6
	}
}
func F_wolfSSL_ASN1_STRING_print(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	v3 = int32(0)
	if l0 == v3 {
		v96 = v3
		return v96
	} else {
		if l1 == int32(0) {
			v96 = v3
			return v96
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
			if v13 <= int32(0) {
			} else {
				if v13 != int32(1) {
					v24 = v3
					for {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
						v31 = v30 + v24
						v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
						if int32(31) < v32 {
						} else {
							switch v32&int32(255) - int32(10) {
							case 0, 3:
							default:
								v39 = int32(46)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v39)
							}
						}
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
						v44 = v41 + v24 + int32(1)
						v45 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
						if int32(31) < v45 {
						} else {
							switch v45&int32(255) - int32(10) {
							case 0, 3:
							default:
								v52 = int32(46)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))) = uint8(v52)
							}
						}
						v55 = v24 + int32(2)
						if v13&int32(2147483646) != v55 {
							v24 = v55
							continue
						} else {
							break
						}
						break
					}
					if v13&int32(1) == int32(0) {
					} else {
						v61 = v55
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
						v68 = v67 + v61
						v69 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
						if int32(31) < v69 {
						} else {
							switch v69&int32(255) - int32(10) {
							case 0, 3:
							default:
								v76 = int32(46)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))) = uint8(v76)
							}
						}
					}
				} else {
					v61 = v3
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
					v68 = v67 + v61
					v69 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
					if int32(31) < v69 {
					} else {
						switch v69&int32(255) - int32(10) {
						case 0, 3:
						default:
							v76 = int32(46)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))) = uint8(v76)
						}
					}
				}
			}
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
			v88 = F_wolfSSL_BIO_write(m, l0, v87, v13)
			mBase = m.M
			v91 = m.ExcPending
			if v91 != 0 {
				return int32(0)
			} else {
				if v88 == v13 {
					v93 = v13
				} else {
					v93 = int32(0)
				}
				v96 = v93
				return v96
			}
		}
	}
}
func F_wolfSSL_ASN1_STRING_to_UTF8(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	v7 = int32(-1)
	if l0 == int32(0) {
		v29 = v7
		return v29
	} else {
		if l1 == int32(0) {
			v29 = v7
			return v29
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
			if v12 == int32(0) {
				v29 = v7
				return v29
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
				if v15 < int32(0) {
					v29 = v7
					return v29
				} else {
					v19 = v15 + int32(1)
					v20 = F_wolfSSL_Malloc(m, v19)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						if v20 == int32(0) {
							v29 = v7
						} else {
							if v19 != 0 {
								base.MemoryCopy(m, v20, v12, v19)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v20
							v29 = v15
						}
						return v29
					}
				}
			}
		}
	}
}
func F_wolfSSL_ASN1_TIME_diff(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v38 int64
	_ = v38
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int64
	_ = v49
	var v51 int64
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int64
	_ = v72
	var v76 int64
	_ = v76
	var v83 int64
	_ = v83
	var v84 int32
	_ = v84
	var v89 int64
	_ = v89
	var v90 int64
	_ = v90
	var v92 int32
	_ = v92
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v119 int64
	_ = v119
	var v124 int64
	_ = v124
	var v126 int64
	_ = v126
	var v128 int32
	_ = v128
	var v132 int64
	_ = v132
	var v134 int32
	_ = v134
	v12 = m.G0
	v14 = v12 - int32(48)
	m.G0 = v14
	if l2|l3 == int32(0) {
		if l0 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
		} else {
		}
		v21 = int32(1)
		if l1 == int32(0) {
			v134 = v21
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
			v134 = v21
		}
		m.G0 = v14 + int32(48)
		return v134
	} else {
		v26 = F_wolfSSL_ASN1_TIME_to_tm(m, l2, v14)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			if v26 == int32(0) {
				v134 = int32(0)
				m.G0 = v14 + int32(48)
				return v134
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
				v38 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33<<(uint(int32(2))%32)+int32(15929568))), 0, 4))))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
				v40 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))))
				v41 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))))
				v42 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))))
				v43 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))))
				v44 = F_wolfSSL_ASN1_TIME_to_tm(m, l3, v14)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return int32(0)
				} else {
					if v44 == int32(0) {
						v134 = int32(0)
					} else {
						v49 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))))
						v51 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))))
						v52 = int32(2)
						v55 = int32(1900)
						v56 = v39 - base.B2i32(v33 < v52) + v55
						v57 = int32(4)
						v58 = base.I32_div_s(v56, v57)
						v59 = int32(-100)
						v60 = base.I32_div_s(v56, v59)
						v62 = int32(400)
						v63 = base.I32_div_s(v56, v62)
						v65 = int32(477)
						v69 = int32(70)
						v72 = int64(365)
						v76 = int64(24)
						v83 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))))
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
						v89 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84<<(uint(v52)%32)+int32(15929568))), 0, 4))))
						v90 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))))
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
						v103 = v92 - base.B2i32(v84 < v52) + v55
						v105 = base.I32_div_s(v103, v57)
						v107 = base.I32_div_s(v103, v59)
						v110 = base.I32_div_s(v103, v62)
						v119 = int64(60)
						v124 = v49 - v43 + (v51+((v41+(base.I64_extend_i32_s(v58+v60+v63-v65)+(v38+v40+base.I64_extend_i32_s(v39-v69)*v72))*v76)*int64(-60)-v42)+(v83+(v89+v90+base.I64_extend_i32_s(v92-v69)*v72+base.I64_extend_i32_s(v105+v107+v110-v65))*v76)*v119)*v119
						if l0 != 0 {
							v126 = base.I64_div_s(v124, int64(86400))
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = uint32(v126)
						} else {
						}
						v128 = int32(1)
						if l1 == int32(0) {
							v134 = v128
						} else {
							v132 = base.I64_rem_s(v124, int64(86400))
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = uint32(v132)
							v134 = v128
						}
					}
					m.G0 = v14 + int32(48)
					return v134
				}
			}
		}
	}
}
func F_wolfSSL_ASN1_TIME_get_length(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		return v6
	}
}
func F_wolfSSL_ASN1_TIME_set_string_X509(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	if l0 == v3 {
		v38 = v3
		m.G0 = v8 + int32(32)
		return v38
	} else {
		if l1 == int32(0) {
			v38 = v3
			m.G0 = v8 + int32(32)
			return v38
		} else {
			v14 = F_strlen(m, l1)
			mBase = m.M
			if int32(31) < v14 {
				v38 = v3
				m.G0 = v8 + int32(32)
				return v38
			} else {
				v18 = v14 + int32(1)
				if v18 != 0 {
					base.MemoryCopy(m, l0, l1, v18)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v14
				if v18 == int32(14) {
					v25 = int32(23)
				} else {
					v25 = int32(24)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v25
				if int32(25) < v14 {
					v38 = int32(0)
					m.G0 = v8 + int32(32)
					return v38
				} else {
					v31 = F_GetTimeString(m, l0, v25, v8, int32(25), v14)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						v38 = base.B2i32(v31 != int32(0))
						m.G0 = v8 + int32(32)
						return v38
					}
				}
			}
		}
	}
}
func F_wolfSSL_ASN1_TYPE_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 8))) = int64(0)
		} else {
		}
		return v3
	}
}
func F_wolfssl_asn1_type_free_value(m *base.Module, l0 int32) {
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
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	switch v4 - int32(4) {
	case 0, 8, 12, 15, 16, 18, 24:
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v40 == int32(0) {
			return
		} else {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 64, 4)))
			if v43 <= int32(0) {
				v56 = v40
				F_wolfSSL_Free(m, v56)
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					return
				} else {
					return
				}
			} else {
				v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 84, 1))))
				if v46&int32(1) == int32(0) {
					v56 = v40
					F_wolfSSL_Free(m, v56)
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						return
					} else {
						return
					}
				} else {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 76, 4)))
					if v51 == int32(0) {
						v56 = v40
						F_wolfSSL_Free(m, v56)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return
						} else {
							return
						}
					} else {
						F_wolfSSL_Free(m, v51)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return
						} else {
							v56 = v40
							F_wolfSSL_Free(m, v56)
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			}
		}
	default:
		return
	case 2:
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v7 == int32(0) {
			return
		} else {
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 1))))
			if v10&int32(2) != 0 {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				if v13 != 0 {
					F_wolfSSL_Free(m, v13)
					mBase = m.M
					v15 = m.ExcPending
					if v15 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(0)
						v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4)))
						if v19 != 0 {
							v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 1))))
							if v20&int32(1) == int32(0) {
								F_wolfSSL_Free(m, v19)
								mBase = m.M
								v32 = m.ExcPending
								if v32 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4))) = int32(0)
									v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 1))))
									if v36&int32(1) != 0 {
										v56 = v7
										F_wolfSSL_Free(m, v56)
										mBase = m.M
										v60 = m.ExcPending
										if v60 != 0 {
											return
										} else {
											return
										}
									} else {
										return
									}
								}
							} else {
								v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
								if v25 == int32(0) {
									F_wolfSSL_Free(m, v19)
									mBase = m.M
									v32 = m.ExcPending
									if v32 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4))) = int32(0)
										v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 1))))
										if v36&int32(1) != 0 {
											v56 = v7
											F_wolfSSL_Free(m, v56)
											mBase = m.M
											v60 = m.ExcPending
											if v60 != 0 {
												return
											} else {
												return
											}
										} else {
											return
										}
									}
								} else {
									F_wolfSSL_Free(m, v25)
									mBase = m.M
									v29 = m.ExcPending
									if v29 != 0 {
										return
									} else {
										F_wolfSSL_Free(m, v19)
										mBase = m.M
										v32 = m.ExcPending
										if v32 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4))) = int32(0)
											v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 1))))
											if v36&int32(1) != 0 {
												v56 = v7
												F_wolfSSL_Free(m, v56)
												mBase = m.M
												v60 = m.ExcPending
												if v60 != 0 {
													return
												} else {
													return
												}
											} else {
												return
											}
										}
									}
								}
							}
						} else {
							v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 1))))
							if v36&int32(1) != 0 {
								v56 = v7
								F_wolfSSL_Free(m, v56)
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
									return
								} else {
									return
								}
							} else {
								return
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(0)
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4)))
					if v19 != 0 {
						v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 1))))
						if v20&int32(1) == int32(0) {
							F_wolfSSL_Free(m, v19)
							mBase = m.M
							v32 = m.ExcPending
							if v32 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4))) = int32(0)
								v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 1))))
								if v36&int32(1) != 0 {
									v56 = v7
									F_wolfSSL_Free(m, v56)
									mBase = m.M
									v60 = m.ExcPending
									if v60 != 0 {
										return
									} else {
										return
									}
								} else {
									return
								}
							}
						} else {
							v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
							if v25 == int32(0) {
								F_wolfSSL_Free(m, v19)
								mBase = m.M
								v32 = m.ExcPending
								if v32 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4))) = int32(0)
									v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 1))))
									if v36&int32(1) != 0 {
										v56 = v7
										F_wolfSSL_Free(m, v56)
										mBase = m.M
										v60 = m.ExcPending
										if v60 != 0 {
											return
										} else {
											return
										}
									} else {
										return
									}
								}
							} else {
								F_wolfSSL_Free(m, v25)
								mBase = m.M
								v29 = m.ExcPending
								if v29 != 0 {
									return
								} else {
									F_wolfSSL_Free(m, v19)
									mBase = m.M
									v32 = m.ExcPending
									if v32 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4))) = int32(0)
										v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 1))))
										if v36&int32(1) != 0 {
											v56 = v7
											F_wolfSSL_Free(m, v56)
											mBase = m.M
											v60 = m.ExcPending
											if v60 != 0 {
												return
											} else {
												return
											}
										} else {
											return
										}
									}
								}
							}
						}
					} else {
						v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 1))))
						if v36&int32(1) != 0 {
							v56 = v7
							F_wolfSSL_Free(m, v56)
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								return
							} else {
								return
							}
						} else {
							return
						}
					}
				}
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4)))
				if v19 != 0 {
					v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 1))))
					if v20&int32(1) == int32(0) {
						F_wolfSSL_Free(m, v19)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4))) = int32(0)
							v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 1))))
							if v36&int32(1) != 0 {
								v56 = v7
								F_wolfSSL_Free(m, v56)
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
									return
								} else {
									return
								}
							} else {
								return
							}
						}
					} else {
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
						if v25 == int32(0) {
							F_wolfSSL_Free(m, v19)
							mBase = m.M
							v32 = m.ExcPending
							if v32 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4))) = int32(0)
								v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 1))))
								if v36&int32(1) != 0 {
									v56 = v7
									F_wolfSSL_Free(m, v56)
									mBase = m.M
									v60 = m.ExcPending
									if v60 != 0 {
										return
									} else {
										return
									}
								} else {
									return
								}
							}
						} else {
							F_wolfSSL_Free(m, v25)
							mBase = m.M
							v29 = m.ExcPending
							if v29 != 0 {
								return
							} else {
								F_wolfSSL_Free(m, v19)
								mBase = m.M
								v32 = m.ExcPending
								if v32 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4))) = int32(0)
									v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 1))))
									if v36&int32(1) != 0 {
										v56 = v7
										F_wolfSSL_Free(m, v56)
										mBase = m.M
										v60 = m.ExcPending
										if v60 != 0 {
											return
										} else {
											return
										}
									} else {
										return
									}
								}
							}
						}
					}
				} else {
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 1))))
					if v36&int32(1) != 0 {
						v56 = v7
						F_wolfSSL_Free(m, v56)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return
						} else {
							return
						}
					} else {
						return
					}
				}
			}
		}
	case 19, 20:
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v39 != 0 {
			v56 = v39
			F_wolfSSL_Free(m, v56)
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				return
			} else {
				return
			}
		} else {
			return
		}
	}
}
