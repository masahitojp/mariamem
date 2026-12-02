package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_X509_ALGOR_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v43 != 0 {
		goto L24
	} else {
		goto L25
	}
L5:
	;
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 72, 1))))
	if v8&int32(2) != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v11 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 4)))
	if v17 != 0 {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	F_wolfSSL_Free(m, v11)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = int32(0)
	goto L8
L12:
	;
	return
L13:
	;
	goto L11
L14:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 1))))
	if v18&int32(1) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 72, 1))))
	if v34&int32(1) == int32(0) {
		goto L4
	} else {
		goto L22
	}
L17:
	;
	F_wolfSSL_Free(m, v17)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L12
	} else {
		goto L21
	}
L18:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
	if v23 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	F_wolfSSL_Free(m, v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L12
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 4))) = int32(0)
	goto L16
L22:
	;
	F_wolfSSL_Free(m, v5)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L12
	} else {
		goto L23
	}
L23:
	;
	goto L4
L24:
	;
	F_wolfssl_asn1_type_free_value(m, v43)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L12
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	F_wolfSSL_Free(m, l0)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L12
	} else {
		goto L29
	}
L27:
	;
	F_wolfSSL_Free(m, v43)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L12
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	goto L3
}
func F_wolfSSL_X509_CRL_get_signature_type(m *base.Module, l0 int32) int32 {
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
	v2 = int32(0)
	if l0 == v2 {
		v10 = v2
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v5 == int32(0) {
			v10 = v2
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 272, 4)))
			v10 = v8
		}
	}
	return v10
}
func F_wolfSSL_X509_CRL_set_issuer_name(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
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
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	v3 = int32(0)
	if l0 == v3 {
		v74 = v3
		return v74
	} else {
		if l1 == int32(0) {
			v74 = v3
			return v74
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v10 == int32(0) {
				v74 = v3
				return v74
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1288, 4)))
				v15 = F_wolfSSL_Malloc(m, int32(1292))
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					if v15 == int32(0) {
						v74 = v3
						return v74
					} else {
						if v15 != 0 {
							v24 = int32(0)
							base.MemoryFill(m, v15+int32(8), v24, int32(1280))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1288, 4))) = v13
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v15 + int32(12)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v24
						} else {
						}
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1288, 4)))
						if v15 != 0 {
							v37 = int32(0)
							base.MemoryFill(m, v15+int32(8), v37, int32(1280))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1288, 4))) = v34
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v15 + int32(12)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v37
						} else {
						}
						v46 = F_wolfSSL_X509_NAME_copy(m, l1, v15)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							if v46 != int32(1) {
								F_FreeX509Name(m, v15)
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									return int32(0)
								} else {
									F_wolfSSL_Free(m, v15)
									mBase = m.M
									v53 = m.ExcPending
									if v53 != 0 {
										return int32(0)
									} else {
										return int32(0)
									}
								}
							} else {
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
								if v57 == int32(0) {
									v69 = v56
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4))) = v15
									v74 = int32(1)
									return v74
								} else {
									F_FreeX509Name(m, v57)
									mBase = m.M
									v61 = m.ExcPending
									if v61 != 0 {
										return int32(0)
									} else {
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4)))
										if v63 == int32(0) {
											v69 = v62
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4))) = v15
											v74 = int32(1)
											return v74
										} else {
											F_wolfSSL_Free(m, v63)
											mBase = m.M
											v67 = m.ExcPending
											if v67 != 0 {
												return int32(0)
											} else {
												v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												v69 = v68
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4))) = v15
												v74 = int32(1)
												return v74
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
func F_wolfSSL_X509_EXTENSION_dup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	v2 = int32(0)
	if l0 == v2 {
		v38 = v2
		return v38
	} else {
		v7 = F_wolfSSL_Malloc(m, int32(132))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				v38 = v2
				return v38
			} else {
				base.MemoryFill(m, v7, int32(0), int32(132))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v16 != 0 {
					v17 = F_wolfSSL_ASN1_OBJECT_dup(m, v16)
					mBase = m.M
					v18 = m.ExcPending
					if v18 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v17
						if v17 == int32(0) {
							F_wolfSSL_X509_EXTENSION_free(m, v7)
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								return int32(0)
							} else {
								v38 = int32(0)
								return v38
							}
						} else {
							v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v23
							v25 = int32(8)
							v29 = F_wolfSSL_ASN1_STRING_copy(m, v7+v25, l0+v25)
							mBase = m.M
							v30 = m.ExcPending
							if v30 != 0 {
								return int32(0)
							} else {
								if v29 == int32(0) {
									F_wolfSSL_X509_EXTENSION_free(m, v7)
									mBase = m.M
									v36 = m.ExcPending
									if v36 != 0 {
										return int32(0)
									} else {
										v38 = int32(0)
										return v38
									}
								} else {
									return v7
								}
							}
						}
					}
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v23
					v25 = int32(8)
					v29 = F_wolfSSL_ASN1_STRING_copy(m, v7+v25, l0+v25)
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return int32(0)
					} else {
						if v29 == int32(0) {
							F_wolfSSL_X509_EXTENSION_free(m, v7)
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								return int32(0)
							} else {
								v38 = int32(0)
								return v38
							}
						} else {
							return v7
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_NAME_get_index_by_OBJ(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	v6 = int32(-1)
	if l1 == int32(0) {
		v111 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v111
L2:
	;
	if l0 == int32(0) {
		v111 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if int32(15) < l2 {
		v111 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v13 == int32(0) {
		v111 = v6
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if int32(14) < l2 {
		v111 = v6
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v19 = l1 + int32(8)
	v22 = l2 | l2>>(uint(int32(31))%32)
	v32 = v22*int32(20) + l0 + int32(628)
	v33 = v22 + int32(1)
	goto L7
L7:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v35 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v111 = int32(-1)
	goto L1
L9:
	;
	v104 = v33 + int32(1)
	if v104 != int32(16) {
		v32 = v32 + int32(20)
		v33 = v104
		goto L7
	} else {
		goto L28
	}
L10:
	;
	v38 = F_strlen(m, v19)
	mBase = m.M
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32-int32(12))), 0, 4)))
	v43 = v41 + int32(8)
	v44 = F_strlen(m, v43)
	mBase = m.M
	if v38 != v44 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	v48 = v46 - int32(1)
	if v48 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v97 == int32(0) {
		v111 = v33
		goto L1
	} else {
		goto L27
	}
L13:
	;
	v97 = int32(0)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if v54 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	v97 = v88 - v90
	goto L12
L17:
	;
	v86 = v43
	v88 = int32(0)
	goto L16
L18:
	;
	goto L19
L19:
	;
	v62 = l1 + int32(9)
	v63 = v43
	v64 = v48 - int32(1)
	v65 = v54
	goto L21
L20:
	;
	v86 = v82
	v88 = v84
	goto L16
L21:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	if v65 != v67 {
		v82 = v63
		v84 = v65
		goto L20
	} else {
		goto L23
	}
L22:
	;
	v82 = v76
	v84 = int32(0)
	goto L20
L23:
	;
	if v67 == int32(0) {
		v82 = v63
		v84 = v65
		goto L20
	} else {
		goto L24
	}
L24:
	;
	if v64 == int32(0) {
		v82 = v63
		v84 = v65
		goto L20
	} else {
		goto L25
	}
L25:
	;
	v73 = int32(1)
	v76 = v63 + v73
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	if v77 != 0 {
		v62 = v62 + v73
		v63 = v76
		v64 = v64 - v73
		v65 = v77
		goto L21
	} else {
		goto L26
	}
L26:
	;
	goto L22
L27:
	;
	goto L9
L28:
	;
	goto L8
}
func F_wolfSSL_X509_OBJECT_get0_X509_CRL(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v2 = int32(0)
	if l0 == v2 {
		v9 = v2
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v5 != int32(2) {
			v9 = v2
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v9 = v8
		}
	}
	return v9
}
func F_wolfSSL_X509_PUBKEY_set(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v229 int32
	_ = v229
	v3 = int32(0)
	if l0 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if l1 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = F_wolfSSL_Malloc(m, int32(12))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v15 == int32(0) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = int64(0)
	v26 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L8
	}
L7:
	;
	F_wolfSSL_Free(m, v15)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L4
	} else {
		goto L95
	}
L8:
	;
	if v26 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v30 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	if v32 == v30 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v26
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	switch v40 - int32(16) {
	case 0:
		goto L19
	default:
		v199 = v26
		goto L15
	case 2:
		goto L20
	}
L12:
	;
	F_wolfSSL_EVP_PKEY_free(m, v32)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	goto L7
L14:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	if v215 == int32(0) {
		goto L7
	} else {
		goto L93
	}
L15:
	;
	F_wolfSSL_X509_ALGOR_free(m, v199)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L4
	} else {
		goto L92
	}
L16:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if v194 == int32(0) {
		goto L14
	} else {
		goto L91
	}
L17:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if v113 != 0 {
		goto L50
	} else {
		goto L51
	}
L18:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 1))))
	if v76&int32(2) != 0 {
		goto L30
	} else {
		goto L31
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(2025223203)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v71 = F_wolfSSL_OBJ_nid2obj_ex(m, v69, int32(0))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L4
	} else {
		goto L28
	}
L20:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v43 == int32(0) {
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if v46 == int32(0) {
		goto L16
	} else {
		goto L22
	}
L22:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	if v49 <= int32(0) {
		goto L16
	} else {
		goto L23
	}
L23:
	;
	v53 = F_wolfSSL_OBJ_nid2obj_ex(m, v49, int32(0))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L4
	} else {
		goto L24
	}
L24:
	;
	if v53 == int32(0) {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(826901527)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v61 = F_wolfSSL_OBJ_nid2obj_ex(m, v59, int32(0))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L4
	} else {
		goto L26
	}
L26:
	;
	if v61 == int32(0) {
		goto L18
	} else {
		goto L27
	}
L27:
	;
	v109 = v61
	v110 = v53
	v111 = int32(6)
	v112 = int32(1)
	goto L17
L28:
	;
	if v71 == int32(0) {
		goto L16
	} else {
		goto L29
	}
L29:
	;
	v109 = v71
	v110 = v3
	v111 = int32(5)
	v112 = v3
	goto L17
L30:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	if v79 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 68, 4)))
	if v85 != 0 {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	F_wolfSSL_Free(m, v79)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L4
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = int32(0)
	goto L32
L36:
	;
	goto L35
L37:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 32, 1))))
	if v86&int32(1) == int32(0) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	goto L39
L39:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 1))))
	if v102&int32(1) == int32(0) {
		goto L16
	} else {
		goto L45
	}
L40:
	;
	F_wolfSSL_Free(m, v85)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L4
	} else {
		goto L44
	}
L41:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 24, 4)))
	if v91 == int32(0) {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	F_wolfSSL_Free(m, v91)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L4
	} else {
		goto L43
	}
L43:
	;
	goto L40
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 68, 4))) = int32(0)
	goto L39
L45:
	;
	F_wolfSSL_Free(m, v53)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L4
	} else {
		goto L46
	}
L46:
	;
	goto L16
L47:
	;
	F_wolfSSL_ASN1_STRING_free(m, v110)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L4
	} else {
		goto L90
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v109
	F_wolfssl_asn1_type_free_value(m, v159)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L4
	} else {
		goto L77
	}
L49:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4))) = v116
	v159 = v116
	goto L48
L50:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
	if v114 != 0 {
		v159 = v114
		goto L48
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 72, 1))))
	if v121&int32(2) != 0 {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	v116 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L4
	} else {
		goto L54
	}
L54:
	;
	if v116 != 0 {
		goto L49
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4))) = int32(0)
	goto L52
L56:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	if v124 != 0 {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	goto L58
L58:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 68, 4)))
	if v130 != 0 {
		goto L63
	} else {
		goto L64
	}
L59:
	;
	F_wolfSSL_Free(m, v124)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L4
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4))) = int32(0)
	goto L58
L62:
	;
	goto L61
L63:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 32, 1))))
	if v131&int32(1) == int32(0) {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	goto L65
L65:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 72, 1))))
	if v147&int32(1) != 0 {
		goto L71
	} else {
		goto L72
	}
L66:
	;
	F_wolfSSL_Free(m, v130)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L4
	} else {
		goto L70
	}
L67:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 24, 4)))
	if v136 == int32(0) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	F_wolfSSL_Free(m, v136)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L4
	} else {
		goto L69
	}
L69:
	;
	goto L66
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 68, 4))) = int32(0)
	goto L65
L71:
	;
	F_wolfSSL_Free(m, v109)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L4
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	if v112 == int32(0) {
		goto L47
	} else {
		goto L75
	}
L74:
	;
	goto L73
L75:
	;
	F_wolfSSL_ASN1_OBJECT_free(m, v110)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L4
	} else {
		goto L76
	}
L76:
	;
	goto L16
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = v111
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v110
	v169 = base.AtomicRmwAdd32(m, l1+int32(16), int32(0), int32(1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = l1
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v171 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	if v172 != 0 {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v15
	return int32(1)
L81:
	;
	F_wolfSSL_X509_ALGOR_free(m, v172)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L4
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	if v175 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	goto L83
L85:
	;
	F_wolfSSL_EVP_PKEY_free(m, v175)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L4
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	F_wolfSSL_Free(m, v171)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L4
	} else {
		goto L89
	}
L88:
	;
	goto L87
L89:
	;
	goto L80
L90:
	;
	goto L16
L91:
	;
	v199 = v194
	goto L15
L92:
	;
	goto L14
L93:
	;
	F_wolfSSL_EVP_PKEY_free(m, v215)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L4
	} else {
		goto L94
	}
L94:
	;
	goto L7
L95:
	;
	goto L1
}
func F_wolfSSL_X509_REQ_get_attr(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	v3 = int32(0)
	if l0 == v3 {
		v37 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v37
L2:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4)))
	if v7 == int32(0) {
		v37 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if int32(0) < l1 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v12 = v7
	v13 = l1
	goto L7
L5:
	;
	v25 = v7
	goto L6
L6:
	;
	v30 = v25 + int32(4)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
	if v31 == int32(5) {
		v37 = v30
		goto L1
	} else {
		goto L14
	}
L7:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	if v16 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v16 == int32(0) {
		v37 = v3
		goto L1
	} else {
		goto L13
	}
L9:
	;
	v17 = int32(1)
	if base.Ui32(v17) < base.Ui32(v13) {
		v12 = v16
		v13 = v13 - v17
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	goto L8
L12:
	;
	goto L11
L13:
	;
	v25 = v16
	goto L6
L14:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v37 = v34
	goto L1
}
func F_wolfSSL_X509_STORE_CTX_get1_chain(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	v2 = int32(0)
	if l0 == v2 {
		v13 = v2
		return v13
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v5 == int32(0) {
			v13 = v2
			return v13
		} else {
			v8 = F_wolfSSL_sk_dup(m, v5)
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				return int32(0)
			} else {
				v13 = v8
				return v13
			}
		}
	}
}
func F_wolfSSL_X509_STORE_CTX_get_error_depth(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-1)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		return v6
	}
}
func F_wolfSSL_X509_STORE_add_crl(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	v8 = int32(-173)
	if l0 == int32(0) {
		v143 = v8
		return v143
	} else {
		if l1 == int32(0) {
			v143 = v8
			return v143
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v13 == int32(0) {
				v143 = v8
				return v143
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4)))
				if v16 == int32(0) {
					v21 = F_wolfSSL_Malloc(m, int32(44))
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return int32(0)
					} else {
						if v21 == int32(0) {
							v143 = int32(0)
							return v143
						} else {
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v13
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4))) = v27
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 8))) = int64(0)
							v37 = F_pthread_mutex_init(m, v21+int32(12), int32(0))
							mBase = m.M
							if v37 != 0 {
								F_wolfSSL_Free(m, v21)
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 4))) = int32(0)
								v47 = l1 + int32(12)
								v50 = F___pthread_mutex_lock(m, v47)
								mBase = m.M
								if v50 != 0 {
									v143 = int32(-106)
									return v143
								} else {
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									v53 = F_DupCRL_list(m, v52)
									mBase = m.M
									v54 = m.ExcPending
									if v54 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v53
										v58 = F___pthread_mutex_unlock(m, v47)
										mBase = m.M
										if v53 == int32(0) {
											F_FreeCRL(m, v21, int32(1))
											mBase = m.M
											v64 = m.ExcPending
											if v64 != 0 {
												return int32(0)
											} else {
												return int32(0)
											}
										} else {
											v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 48, 4))) = v21
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v21
											v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v72 = F_wolfSSL_CertManagerEnableCRL(m, v70, int32(1))
											mBase = m.M
											v73 = m.ExcPending
											if v73 != 0 {
												return int32(0)
											} else {
												return base.B2i32(v72 == int32(1))
											}
										}
									}
								}
							}
						}
					}
				} else {
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					if v77 != 0 {
						v80 = v16 + int32(12)
						v83 = F___pthread_mutex_lock(m, v80)
						mBase = m.M
						if v83 != 0 {
							v143 = int32(-106)
							return v143
						} else {
							if l1 == v16 {
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								v87 = F_DupCRL_list(m, v86)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int32(0)
								} else {
									v109 = v87
									v114 = v16 + int32(8)
									for {
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
										if v119 != 0 {
											v114 = v119 + int32(12)
											continue
										} else {
											break
										}
										break
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = v109
									v125 = F___pthread_mutex_unlock(m, v80)
									mBase = m.M
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v135 = v127
									v137 = F_wolfSSL_CertManagerEnableCRL(m, v135, int32(1))
									mBase = m.M
									v138 = m.ExcPending
									if v138 != 0 {
										return int32(0)
									} else {
										v143 = base.B2i32(v137 == int32(1))
										return v143
									}
								}
							} else {
								v90 = l1 + int32(12)
								v93 = F___pthread_mutex_lock(m, v90)
								mBase = m.M
								if v93 != 0 {
									v97 = F___pthread_mutex_unlock(m, v80)
									mBase = m.M
									return int32(-106)
								} else {
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									v102 = F_DupCRL_list(m, v101)
									mBase = m.M
									v103 = m.ExcPending
									if v103 != 0 {
										return int32(0)
									} else {
										v106 = F___pthread_mutex_unlock(m, v90)
										mBase = m.M
										v109 = v102
										v114 = v16 + int32(8)
										for {
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
											if v119 != 0 {
												v114 = v119 + int32(12)
												continue
											} else {
												break
											}
											break
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = v109
										v125 = F___pthread_mutex_unlock(m, v80)
										mBase = m.M
										v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v135 = v127
										v137 = F_wolfSSL_CertManagerEnableCRL(m, v135, int32(1))
										mBase = m.M
										v138 = m.ExcPending
										if v138 != 0 {
											return int32(0)
										} else {
											v143 = base.B2i32(v137 == int32(1))
											return v143
										}
									}
								}
							}
						}
					} else {
						v135 = v13
						v137 = F_wolfSSL_CertManagerEnableCRL(m, v135, int32(1))
						mBase = m.M
						v138 = m.ExcPending
						if v138 != 0 {
							return int32(0)
						} else {
							v143 = base.B2i32(v137 == int32(1))
							return v143
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_STORE_set_default_paths(m *base.Module, l0 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v5 = F_getenv(m, int32(8779163))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v10 = F_wc_strdup_ex(m, v5, int32(38))
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			v14 = F_getenv(m, int32(8742279))
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				v17 = F_wc_strdup_ex(m, v14, int32(38))
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					v19 = F_wolfSSL_X509_STORE_load_locations(m, l0, v10, v17)
					v20 = m.ExcPending
					if v20 != 0 {
						return int32(0)
					} else {
						if v10 != 0 {
							F_wolfSSL_Free(m, v10)
							v22 = m.ExcPending
							if v22 != 0 {
								return int32(0)
							} else {
								if v17 != 0 {
									F_wolfSSL_Free(m, v17)
									v24 = m.ExcPending
									if v24 != 0 {
										return int32(0)
									} else {
										return v19
									}
								} else {
									return v19
								}
							}
						} else {
							if v17 != 0 {
								F_wolfSSL_Free(m, v17)
								v24 = m.ExcPending
								if v24 != 0 {
									return int32(0)
								} else {
									return v19
								}
							} else {
								return v19
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_VERIFY_PARAM_new(m *base.Module) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_wolfSSL_Malloc(m, int32(336))
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			base.MemoryFill(m, v3, int32(0), int32(336))
		} else {
		}
		return v3
	}
}
func F_wolfSSL_X509_check_ca(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = int32(1)
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 161, 1))))
		if v8&v7 != 0 {
			v16 = v7
		} else {
			v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
			v12 = int32(4)
			v16 = int32(base.Ui32(v11)>>(uint(v12)%32)) & v12
		}
		return v16
	}
}
func F_wolfSSL_X509_cmp_current_time(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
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
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	v2 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(112)
	m.G0 = v6
	if l0 == v2 {
		v96 = v2
		m.G0 = v6 + int32(112)
		return v96
	} else {
		v11 = F_wc_Time(m, int32(0))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 8))) = v11
			v18 = F_wolfSSL_ASN1_TIME_to_tm(m, l0, v6+int32(56))
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				if v18 == int32(0) {
					v96 = v2
				} else {
					v25 = v6 + int32(8)
					v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(104))), 0, 8)))
					v27 = F___secs_to_tm(m, v26, v25)
					mBase = m.M
					if v27 < int32(0) {
						v30 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(61)
						v38 = int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 4))) = int32(15919683)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 8))) = int64(0)
						v38 = v25
					}
					if v38 == int32(0) {
						v96 = int32(-337)
					} else {
						v42 = int32(1)
						v45 = v6 + int32(56)
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
						if v51 < v50 {
							v93 = v42
						} else {
							if v50 != v51 {
								v93 = int32(0)
							} else {
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4)))
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
								if v55 < v54 {
									v93 = v42
								} else {
									if v54 != v55 {
										v93 = int32(0)
									} else {
										v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
										if v59 < v58 {
											v93 = v42
										} else {
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
											v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
											if v61 == v62 {
												v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
												v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
												if v65 < v64 {
													v93 = v42
												} else {
													v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
													v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
													if v67 != v68 {
														v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
														v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
														if v76 != v77 {
															v93 = int32(0)
														} else {
															v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
															v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
															if v79 != v80 {
																v93 = int32(0)
															} else {
																v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
																v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
																if v82 != v83 {
																	v93 = int32(0)
																} else {
																	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
																	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
																	if v86 < v85 {
																		v93 = v42
																	} else {
																		v93 = int32(0)
																	}
																}
															}
														}
													} else {
														v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
														v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
														if v70 != v71 {
															v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
															v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
															if v76 != v77 {
																v93 = int32(0)
															} else {
																v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
																v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
																if v79 != v80 {
																	v93 = int32(0)
																} else {
																	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
																	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
																	if v82 != v83 {
																		v93 = int32(0)
																	} else {
																		v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
																		v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
																		if v86 < v85 {
																			v93 = v42
																		} else {
																			v93 = int32(0)
																		}
																	}
																}
															}
														} else {
															v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
															v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
															if v74 < v73 {
																v93 = v42
															} else {
																v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
																v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
																if v76 != v77 {
																	v93 = int32(0)
																} else {
																	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
																	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
																	if v79 != v80 {
																		v93 = int32(0)
																	} else {
																		v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
																		v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
																		if v82 != v83 {
																			v93 = int32(0)
																		} else {
																			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
																			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
																			if v86 < v85 {
																				v93 = v42
																			} else {
																				v93 = int32(0)
																			}
																		}
																	}
																}
															}
														}
													}
												}
											} else {
												v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
												v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
												if v67 != v68 {
													v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
													v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
													if v76 != v77 {
														v93 = int32(0)
													} else {
														v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
														v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
														if v79 != v80 {
															v93 = int32(0)
														} else {
															v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
															v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
															if v82 != v83 {
																v93 = int32(0)
															} else {
																v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
																v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
																if v86 < v85 {
																	v93 = v42
																} else {
																	v93 = int32(0)
																}
															}
														}
													}
												} else {
													v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
													v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
													if v70 != v71 {
														v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
														v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
														if v76 != v77 {
															v93 = int32(0)
														} else {
															v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
															v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
															if v79 != v80 {
																v93 = int32(0)
															} else {
																v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
																v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
																if v82 != v83 {
																	v93 = int32(0)
																} else {
																	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
																	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
																	if v86 < v85 {
																		v93 = v42
																	} else {
																		v93 = int32(0)
																	}
																}
															}
														}
													} else {
														v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
														v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
														if v74 < v73 {
															v93 = v42
														} else {
															v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
															v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
															if v76 != v77 {
																v93 = int32(0)
															} else {
																v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
																v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
																if v79 != v80 {
																	v93 = int32(0)
																} else {
																	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
																	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
																	if v82 != v83 {
																		v93 = int32(0)
																	} else {
																		v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
																		v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
																		if v86 < v85 {
																			v93 = v42
																		} else {
																			v93 = int32(0)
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
						if v93 != 0 {
							v94 = v42
						} else {
							v94 = int32(-1)
						}
						v96 = v94
					}
				}
				m.G0 = v6 + int32(112)
				return v96
			}
		}
	}
}
func F_wolfSSL_X509_d2i_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v16 int32
	_ = v16
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(1424)
	m.G0 = v9
	if l1 == v5 {
		v114 = v5
		if l0 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v114
		} else {
		}
		m.G0 = v9 + int32(1424)
		return v114
	} else {
		if l2 == int32(0) {
			v114 = v5
			if l0 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v114
			} else {
			}
			m.G0 = v9 + int32(1424)
			return v114
		} else {
			v15, v15__h = 0x0, 0x0
			if v9 != 0 {
				v16 = int32(0)
				base.MemoryFill(m, v9, v16, int32(1420))
				v19, v19__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v9, int32(1272), v19, v19__h)
				v22 = int32(12)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1148, 1))) = uint8(v22)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1136, 1))) = uint8(v22)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1124, 1))) = uint8(v22)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1112, 1))) = uint8(v22)
				v30 = int32(19)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1100, 1))) = uint8(v30)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1088, 1))) = uint8(v22)
				v34 = int32(127)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1006, 2))) = uint16(v34)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 856, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 852, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 844, 4))) = l1
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 1))) = uint8(v22)
				base.Simd_p_v128_store(m, v9, int32(1256), v15, v15__h)
				base.Simd_p_v128_store(m, v9, int32(1288), v15, v15__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1304, 4))) = v16
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1252, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1276, 4))) = int32(-2)
			} else {
			}
			v50 = int32(0)
			v54 = F_ParseCertRelative(m, v9, v50, v50, v50, v50)
			mBase = m.M
			v57 = m.ExcPending
			if v57 != 0 {
				return int32(0)
			} else {
				if v54 != 0 {
					v110 = v5
					F_FreeDecodedCert(m, v9)
					mBase = m.M
					v112 = m.ExcPending
					if v112 != 0 {
						return int32(0)
					} else {
						v114 = v110
						if l0 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v114
						} else {
						}
						m.G0 = v9 + int32(1424)
						return v114
					}
				} else {
					v59 = F_wolfSSL_Malloc(m, int32(3420))
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						return int32(0)
					} else {
						if v59 == int32(0) {
							v110 = v5
							F_FreeDecodedCert(m, v9)
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
								return int32(0)
							} else {
								v114 = v110
								if l0 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v114
								} else {
								}
								m.G0 = v9 + int32(1424)
								return v114
							}
						} else {
							v63 = int32(1)
							if v59 != 0 {
								v64 = int32(0)
								base.MemoryFill(m, v59, v64, int32(3420))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 156, 4))) = l3
								v71 = int32(1280)
								base.MemoryFill(m, v59+int32(760), v64, v71)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 2040, 4))) = l3
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 752, 4))) = v59 + int32(764)
								base.MemoryFill(m, v59+int32(2052), v64, v71)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 3332, 4))) = l3
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 2044, 4))) = v59 + int32(2056)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 160, 1))) = uint8(v63)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(164))), 0, 4))) = int32(1)
							} else {
							}
							v91 = F_CopyDecodedToX509(m, v59, v9)
							mBase = m.M
							v92 = m.ExcPending
							if v92 != 0 {
								return int32(0)
							} else {
								if v91 == int32(0) {
									v110 = v59
									F_FreeDecodedCert(m, v9)
									mBase = m.M
									v112 = m.ExcPending
									if v112 != 0 {
										return int32(0)
									} else {
										v114 = v110
										if l0 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v114
										} else {
										}
										m.G0 = v9 + int32(1424)
										return v114
									}
								} else {
									v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 160, 1))))
									if v95 == int32(0) {
										v110 = v5
										F_FreeDecodedCert(m, v9)
										mBase = m.M
										v112 = m.ExcPending
										if v112 != 0 {
											return int32(0)
										} else {
											v114 = v110
											if l0 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v114
											} else {
											}
											m.G0 = v9 + int32(1424)
											return v114
										}
									} else {
										v100 = int32(1)
										v102 = base.AtomicRmwSub32(m, v59+int32(164), int32(0), v100)
										if v102 != v100 {
											v110 = v5
											F_FreeDecodedCert(m, v9)
											mBase = m.M
											v112 = m.ExcPending
											if v112 != 0 {
												return int32(0)
											} else {
												v114 = v110
												if l0 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v114
												} else {
												}
												m.G0 = v9 + int32(1424)
												return v114
											}
										} else {
											F_FreeX509(m, v59)
											mBase = m.M
											v106 = m.ExcPending
											if v106 != 0 {
												return int32(0)
											} else {
												F_wolfSSL_Free(m, v59)
												mBase = m.M
												v108 = m.ExcPending
												if v108 != 0 {
													return int32(0)
												} else {
													v110 = v5
													F_FreeDecodedCert(m, v9)
													mBase = m.M
													v112 = m.ExcPending
													if v112 != 0 {
														return int32(0)
													} else {
														v114 = v110
														if l0 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v114
														} else {
														}
														m.G0 = v9 + int32(1424)
														return v114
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
func F_wolfSSL_X509_dup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v2 = int32(0)
	if l0 == v2 {
		v17 = v2
		return v17
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		if v6 == int32(0) {
			v17 = v2
			return v17
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
			v13 = F_wolfSSL_X509_d2i_ex(m, int32(0), v10, v11, v12)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				v17 = v13
				return v17
			}
		}
	}
}
func F_wolfSSL_X509_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	if l0 == int32(0) {
		return
	} else {
		v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))))
		if v4 == int32(0) {
			return
		} else {
			v9 = int32(1)
			v11 = base.AtomicRmwSub32(m, l0+int32(164), int32(0), v9)
			if v11 != v9 {
				return
			} else {
				F_FreeX509(m, l0)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return
				} else {
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v17 = m.ExcPending
					if v17 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_get_serialNumber(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	v2 = int32(0)
	v5, v5__h = 0x0, 0x0
	if l0 == v2 {
		v129 = v2
		return v129
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		if v8 != 0 {
			v129 = v8
			return v129
		} else {
			v11 = F_wolfSSL_Malloc(m, int32(44))
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				if v11 == int32(0) {
					v129 = int32(0)
					return v129
				} else {
					v17, v17__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v11, int32(16), v17, v17__h)
					v20 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v20
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8))) = int64(0)
					base.Simd_p_v128_store(m, v11, v20, v5, v5__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = int32(20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v11
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if int32(19) <= v29 {
						v34 = F_wolfSSL_Malloc(m, v29+int32(2))
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v34
							if v34 == int32(0) {
								F_wolfSSL_Free(m, v11)
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							} else {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v43 + int32(2)
								v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
								v49 = v47 | int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v49)
								v51 = v34
								v52 = int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))) = uint8(v52)
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
								v57 = v55 + int32(1)
								if base.Ui32(v54) <= base.Ui32(int32(127)) {
									if v57 == int32(0) {
										v106 = int32(1)
										v114 = v106
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v54)
										v114 = int32(1)
									}
								} else {
									if base.Ui32(int32(16777215)) < base.Ui32(v54) {
										v78 = int32(4)
									} else {
										if base.Ui32(int32(65535)) < base.Ui32(v54) {
											v78 = int32(3)
										} else {
											if base.Ui32(v54) < base.Ui32(int32(256)) {
												v77 = int32(1)
											} else {
												v77 = int32(2)
											}
											v78 = v77
										}
									}
									if v57 == int32(0) {
										v114 = v78 + int32(1)
									} else {
										v82 = v78 | int32(128)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v82)
										v87 = int32(1)
										v88 = v78
										for {
											v90 = int32(255)
											v96 = int32(base.Ui32(v54) >> (uint(v88&v90<<(uint(int32(3))%32)-int32(8)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v87)), 0, 1))) = uint8(v96)
											v98 = int32(1)
											v99 = v87 + v98
											v101 = v88 - v98
											if v101&v90 != 0 {
												v87 = v99
												v88 = v101
												continue
											} else {
												break
											}
											break
										}
										v106 = v99
										v114 = v106
									}
								}
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if v115 != 0 {
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
									base.MemoryCopy(m, v116+v114+int32(1), l0+int32(356), v115)
								} else {
								}
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v123 + int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v11
								v129 = v11
								return v129
							}
						}
					} else {
						v51 = v11
						v52 = int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))) = uint8(v52)
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
						v57 = v55 + int32(1)
						if base.Ui32(v54) <= base.Ui32(int32(127)) {
							if v57 == int32(0) {
								v106 = int32(1)
								v114 = v106
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v54)
								v114 = int32(1)
							}
						} else {
							if base.Ui32(int32(16777215)) < base.Ui32(v54) {
								v78 = int32(4)
							} else {
								if base.Ui32(int32(65535)) < base.Ui32(v54) {
									v78 = int32(3)
								} else {
									if base.Ui32(v54) < base.Ui32(int32(256)) {
										v77 = int32(1)
									} else {
										v77 = int32(2)
									}
									v78 = v77
								}
							}
							if v57 == int32(0) {
								v114 = v78 + int32(1)
							} else {
								v82 = v78 | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v82)
								v87 = int32(1)
								v88 = v78
								for {
									v90 = int32(255)
									v96 = int32(base.Ui32(v54) >> (uint(v88&v90<<(uint(int32(3))%32)-int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v87)), 0, 1))) = uint8(v96)
									v98 = int32(1)
									v99 = v87 + v98
									v101 = v88 - v98
									if v101&v90 != 0 {
										v87 = v99
										v88 = v101
										continue
									} else {
										break
									}
									break
								}
								v106 = v99
								v114 = v106
							}
						}
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v115 != 0 {
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
							base.MemoryCopy(m, v116+v114+int32(1), l0+int32(356), v115)
						} else {
						}
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v123 + int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v11
						v129 = v11
						return v129
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_issuer_name_hash(m *base.Module, l0 int32) int32 {
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	if l0 == int32(0) {
		return int32(0)
	} else {
		v8 = F_X509NameHash(m, l0+int32(752))
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return v8
		}
	}
}
func F_wolfSSL_X509_load_certificate_buffer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v4 = int32(0)
	v7 = F_loadX509orX509REQFromBuffer(m, l0, l1, l2, v4, v4, v4)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F_wolfSSL_X509_print_fp(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v3 = int32(0)
	if l0 == v3 {
		v29 = v3
		return v29
	} else {
		if l1 == int32(0) {
			v29 = v3
			return v29
		} else {
			v10 = F_wolfSSL_BIO_new(m, int32(18530588))
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				if v10 == int32(0) {
					v29 = v3
					return v29
				} else {
					v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 1))))
					if v16 == int32(6) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = l0
						v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 81, 1))))
						v22 = v20 & int32(253)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 81, 1))) = uint8(v22)
						v24 = F_wolfSSL_X509_print_ex(m, v10, l1, v3, v3)
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							return int32(0)
						} else {
							v26 = v24
							v27 = F_wolfSSL_BIO_free(m, v10)
							mBase = m.M
							v28 = m.ExcPending
							if v28 != 0 {
								return int32(0)
							} else {
								v29 = v26
								return v29
							}
						}
					} else {
						v26 = v3
						v27 = F_wolfSSL_BIO_free(m, v10)
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							return int32(0)
						} else {
							v29 = v26
							return v29
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_set_version(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	v3 = int32(0)
	if l0 == v3 {
		v12 = v3
	} else {
		if base.Ui32(int32(2147483646)) < base.Ui32(l1) {
			v12 = v3
		} else {
			v8 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1 + v8
			v12 = v8
		}
	}
	return v12
}
func F_wolfSSL_X509_time_adj_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int64
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	if l3 != 0 {
		v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
		v6 = F_wolfSSL_ASN1_TIME_adj(m, l0, v5, l1, l2)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			return v6
		}
	} else {
		v12 = F_wc_Time(m, int32(0))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			v14 = F_wolfSSL_ASN1_TIME_adj(m, l0, v12, l1, l2)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				return v14
			}
		}
	}
}
func F_wolfSSL_X509_verify(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	v7 = int32(-1)
	if l0 == int32(0) {
		v38 = v7
		return v38
	} else {
		if l1 == int32(0) {
			v38 = v7
			return v38
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			if v12 == int32(0) {
				v38 = v7
				return v38
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
				if v15 == int32(0) {
					v38 = v7
					return v38
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v20 = v18 - int32(16)
					if base.Ui32(int32(2)) < base.Ui32(v20) {
						v38 = v7
						return v38
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20<<(uint(int32(2))%32)+int32(15928740))), 0, 4)))
						v32 = F_CheckCertSignaturePubKey(m, v15, v23, v24, v25, v26, v31)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return int32(0)
						} else {
							v38 = base.B2i32(v32 == int32(0))
							return v38
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_verify_cert_error_string(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v37 int32
	_ = v37
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	if int32(0) < l0 {
		v6 = l0 - int32(3)
		if base.Ui32(int32(62)) <= base.Ui32(v6) {
			v24 = int32(0) - l0
			if base.B2i32(base.Ui32(int32(999)) < base.Ui32(v24+int32(1999)))&base.B2i32(base.Ui32(int32(204)) <= base.Ui32(v24+int32(300))) == int32(0) {
				v37 = F_wc_GetErrorString(m, v24)
				mBase = m.M
				v54 = v37
			} else {
				if v24 == int32(0) {
					v54 = int32(8579752)
				} else {
					if base.Ui32(v24) <= base.Ui32(int32(-518)) {
						v54 = int32(8534982)
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24<<(uint(int32(2))%32)+int32(18524224))), 0, 4)))
						v54 = v51
					}
				}
			}
		} else {
			if base.I32_wrap_i64(int64(base.Ui64(int64(2882303761626074817))>>(uint(base.I64_extend_i32_u(v6))%64)))&int32(1) == int32(0) {
				v24 = int32(0) - l0
				if base.B2i32(base.Ui32(int32(999)) < base.Ui32(v24+int32(1999)))&base.B2i32(base.Ui32(int32(204)) <= base.Ui32(v24+int32(300))) == int32(0) {
					v37 = F_wc_GetErrorString(m, v24)
					mBase = m.M
					v54 = v37
				} else {
					if v24 == int32(0) {
						v54 = int32(8579752)
					} else {
						if base.Ui32(v24) <= base.Ui32(int32(-518)) {
							v54 = int32(8534982)
						} else {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24<<(uint(int32(2))%32)+int32(18524224))), 0, 4)))
							v54 = v51
						}
					}
				}
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6<<(uint(int32(2))%32)+int32(18521908))), 0, 4)))
				v54 = v21
			}
		}
	} else {
		v24 = l0
		if base.B2i32(base.Ui32(int32(999)) < base.Ui32(v24+int32(1999)))&base.B2i32(base.Ui32(int32(204)) <= base.Ui32(v24+int32(300))) == int32(0) {
			v37 = F_wc_GetErrorString(m, v24)
			mBase = m.M
			v54 = v37
		} else {
			if v24 == int32(0) {
				v54 = int32(8579752)
			} else {
				if base.Ui32(v24) <= base.Ui32(int32(-518)) {
					v54 = int32(8534982)
				} else {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24<<(uint(int32(2))%32)+int32(18524224))), 0, 4)))
					v54 = v51
				}
			}
		}
	}
	return v54
}
