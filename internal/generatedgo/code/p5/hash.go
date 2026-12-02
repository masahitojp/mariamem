package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_HashForSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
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
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v167 int32
	_ = v167
	if l2 <= int32(2025223205) {
		if l2 <= int32(1280016918) {
			if l2 == int32(826901015) {
				v57 = m.G0
				v59 = v57 - int32(112)
				m.G0 = v59
				v61 = F_wc_InitSha_ex(m, v59, l6, l7)
				mBase = m.M
				if v61 == int32(0) {
					v64 = F_wc_ShaUpdate(m, v59, l0, l1)
					mBase = m.M
					if v64 == int32(0) {
						v67 = F_wc_ShaFinal(m, v59, l3)
						mBase = m.M
						v68 = v67
					} else {
						v68 = v64
					}
					v69 = v68
				} else {
					v69 = v61
				}
				m.G0 = v59 + int32(112)
				if v69 != 0 {
					v167 = v69
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2097410353)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(20)
					v167 = int32(0)
				}
				return v167
			} else {
				if l2 == int32(827032082) {
					v57 = m.G0
					v59 = v57 - int32(112)
					m.G0 = v59
					v61 = F_wc_InitSha_ex(m, v59, l6, l7)
					mBase = m.M
					if v61 == int32(0) {
						v64 = F_wc_ShaUpdate(m, v59, l0, l1)
						mBase = m.M
						if v64 == int32(0) {
							v67 = F_wc_ShaFinal(m, v59, l3)
							mBase = m.M
							v68 = v67
						} else {
							v68 = v64
						}
						v69 = v68
					} else {
						v69 = v61
					}
					m.G0 = v59 + int32(112)
					if v69 != 0 {
						v167 = v69
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2097410353)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(20)
						v167 = int32(0)
					}
					return v167
				} else {
					if l2 != int32(1246462487) {
						return int32(-232)
					} else {
						v144 = m.G0
						v146 = v144 - int32(224)
						m.G0 = v146
						v148 = F_wc_InitSha512_ex(m, v146, l6, l7)
						mBase = m.M
						if v148 == int32(0) {
							v151 = F_wc_Sha512Update(m, v146, l0, l1)
							mBase = m.M
							if v151 == int32(0) {
								v154 = F_wc_Sha512Final(m, v146, l3)
								mBase = m.M
								v155 = v154
							} else {
								v155 = v151
							}
							F_wc_Sha512Free(m, v146)
							mBase = m.M
							v157 = v155
						} else {
							v157 = v148
						}
						m.G0 = v146 + int32(224)
						if v157 != 0 {
							v167 = v157
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2092137209)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(64)
							v167 = int32(0)
						}
						return v167
					}
				}
			}
		} else {
			if l2 == int32(1280016919) {
				v78 = m.G0
				v80 = v78 - int32(112)
				m.G0 = v80
				v82 = F_wc_InitSha256_ex(m, v80, l6, l7)
				mBase = m.M
				if v82 == int32(0) {
					v85 = F_wc_Sha256Update(m, v80, l0, l1)
					mBase = m.M
					if v85 == int32(0) {
						v88 = F_wc_Sha256Final(m, v80, l3)
						mBase = m.M
						v89 = v88
					} else {
						v89 = v85
					}
					F_wc_Sha224Free(m, v80)
					mBase = m.M
					v91 = v89
				} else {
					v91 = v82
				}
				m.G0 = v80 + int32(112)
				if v91 != 0 {
					v167 = v91
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2092137211)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(32)
					v167 = int32(0)
				}
				return v167
			} else {
				if l2 == int32(1296794135) {
					v100 = m.G0
					v102 = v100 - int32(224)
					m.G0 = v102
					v104 = F_wc_InitSha384_ex(m, v102, l6, l7)
					mBase = m.M
					if v104 == int32(0) {
						v107 = F_wc_Sha512Update(m, v102, l0, l1)
						mBase = m.M
						if v107 == int32(0) {
							v110 = F_wc_Sha384Final(m, v102, l3)
							mBase = m.M
							v111 = v110
						} else {
							v111 = v107
						}
						F_wc_Sha512Free(m, v102)
						mBase = m.M
						v113 = v111
					} else {
						v113 = v104
					}
					m.G0 = v102 + int32(224)
					if v113 != 0 {
						v167 = v113
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2092137208)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(48)
						v167 = int32(0)
					}
					return v167
				} else {
					if l2 != int32(1330348567) {
						return int32(-232)
					} else {
						v122 = m.G0
						v124 = v122 - int32(112)
						m.G0 = v124
						v126 = F_wc_InitSha224_ex(m, v124, l6, l7)
						mBase = m.M
						if v126 == int32(0) {
							v129 = F_wc_Sha256Update(m, v124, l0, l1)
							mBase = m.M
							if v129 == int32(0) {
								v132 = F_wc_Sha224Final(m, v124, l3)
								mBase = m.M
								v133 = v132
							} else {
								v133 = v129
							}
							F_wc_Sha224Free(m, v124)
							mBase = m.M
							v135 = v133
						} else {
							v135 = v126
						}
						m.G0 = v124 + int32(112)
						if v135 != 0 {
							v167 = v135
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2092137214)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(28)
							v167 = int32(0)
						}
						return v167
					}
				}
			}
		}
	} else {
		switch l2 - int32(2025223206) {
		case 0:
			v36 = m.G0
			v38 = v36 - int32(96)
			m.G0 = v38
			v40 = F_wc_InitMd5_ex(m, v38, l6, l7)
			mBase = m.M
			if v40 == int32(0) {
				v43 = F_wc_Md5Update(m, v38, l0, l1)
				mBase = m.M
				if v43 == int32(0) {
					v46 = F_wc_Md5Final(m, v38, l3)
					mBase = m.M
					v47 = v46
				} else {
					v47 = v43
				}
				v48 = v47
			} else {
				v48 = v40
			}
			m.G0 = v38 + int32(96)
			if v48 != 0 {
				v167 = v48
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(55217117)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(16)
				v167 = int32(0)
			}
			return v167
		case 1:
			v57 = m.G0
			v59 = v57 - int32(112)
			m.G0 = v59
			v61 = F_wc_InitSha_ex(m, v59, l6, l7)
			mBase = m.M
			if v61 == int32(0) {
				v64 = F_wc_ShaUpdate(m, v59, l0, l1)
				mBase = m.M
				if v64 == int32(0) {
					v67 = F_wc_ShaFinal(m, v59, l3)
					mBase = m.M
					v68 = v67
				} else {
					v68 = v64
				}
				v69 = v68
			} else {
				v69 = v61
			}
			m.G0 = v59 + int32(112)
			if v69 != 0 {
				v167 = v69
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2097410353)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(20)
				v167 = int32(0)
			}
			return v167
		case 2, 4, 5, 7:
			return int32(-232)
		case 3:
			v78 = m.G0
			v80 = v78 - int32(112)
			m.G0 = v80
			v82 = F_wc_InitSha256_ex(m, v80, l6, l7)
			mBase = m.M
			if v82 == int32(0) {
				v85 = F_wc_Sha256Update(m, v80, l0, l1)
				mBase = m.M
				if v85 == int32(0) {
					v88 = F_wc_Sha256Final(m, v80, l3)
					mBase = m.M
					v89 = v88
				} else {
					v89 = v85
				}
				F_wc_Sha224Free(m, v80)
				mBase = m.M
				v91 = v89
			} else {
				v91 = v82
			}
			m.G0 = v80 + int32(112)
			if v91 != 0 {
				v167 = v91
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2092137211)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(32)
				v167 = int32(0)
			}
			return v167
		case 6:
			v122 = m.G0
			v124 = v122 - int32(112)
			m.G0 = v124
			v126 = F_wc_InitSha224_ex(m, v124, l6, l7)
			mBase = m.M
			if v126 == int32(0) {
				v129 = F_wc_Sha256Update(m, v124, l0, l1)
				mBase = m.M
				if v129 == int32(0) {
					v132 = F_wc_Sha224Final(m, v124, l3)
					mBase = m.M
					v133 = v132
				} else {
					v133 = v129
				}
				F_wc_Sha224Free(m, v124)
				mBase = m.M
				v135 = v133
			} else {
				v135 = v126
			}
			m.G0 = v124 + int32(112)
			if v135 != 0 {
				v167 = v135
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2092137214)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(28)
				v167 = int32(0)
			}
			return v167
		case 8:
			v100 = m.G0
			v102 = v100 - int32(224)
			m.G0 = v102
			v104 = F_wc_InitSha384_ex(m, v102, l6, l7)
			mBase = m.M
			if v104 == int32(0) {
				v107 = F_wc_Sha512Update(m, v102, l0, l1)
				mBase = m.M
				if v107 == int32(0) {
					v110 = F_wc_Sha384Final(m, v102, l3)
					mBase = m.M
					v111 = v110
				} else {
					v111 = v107
				}
				F_wc_Sha512Free(m, v102)
				mBase = m.M
				v113 = v111
			} else {
				v113 = v104
			}
			m.G0 = v102 + int32(224)
			if v113 != 0 {
				v167 = v113
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2092137208)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(48)
				v167 = int32(0)
			}
			return v167
		case 9:
			v144 = m.G0
			v146 = v144 - int32(224)
			m.G0 = v146
			v148 = F_wc_InitSha512_ex(m, v146, l6, l7)
			mBase = m.M
			if v148 == int32(0) {
				v151 = F_wc_Sha512Update(m, v146, l0, l1)
				mBase = m.M
				if v151 == int32(0) {
					v154 = F_wc_Sha512Final(m, v146, l3)
					mBase = m.M
					v155 = v154
				} else {
					v155 = v151
				}
				F_wc_Sha512Free(m, v146)
				mBase = m.M
				v157 = v155
			} else {
				v157 = v148
			}
			m.G0 = v146 + int32(224)
			if v157 != 0 {
				v167 = v157
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2092137209)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(64)
				v167 = int32(0)
			}
			return v167
		default:
			if l2 == int32(2108914424) {
				v78 = m.G0
				v80 = v78 - int32(112)
				m.G0 = v80
				v82 = F_wc_InitSha256_ex(m, v80, l6, l7)
				mBase = m.M
				if v82 == int32(0) {
					v85 = F_wc_Sha256Update(m, v80, l0, l1)
					mBase = m.M
					if v85 == int32(0) {
						v88 = F_wc_Sha256Final(m, v80, l3)
						mBase = m.M
						v89 = v88
					} else {
						v89 = v85
					}
					F_wc_Sha224Free(m, v80)
					mBase = m.M
					v91 = v89
				} else {
					v91 = v82
				}
				m.G0 = v80 + int32(112)
				if v91 != 0 {
					v167 = v91
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2092137211)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(32)
					v167 = int32(0)
				}
				return v167
			} else {
				if l2 == int32(2140104148) {
					v167 = int32(0)
					return v167
				} else {
					return int32(-232)
				}
			}
		}
	}
}
func F_PickHashSigAlgo(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v167 int32
	_ = v167
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v226 int32
	_ = v226
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v255 int32
	_ = v255
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v318 int32
	_ = v318
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	v25 = base.B2i32(v23 != int32(3))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	v29 = v25 | base.B2i32(base.Ui32(v26) < base.Ui32(int32(4)))
	if v29 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v30 = int32(510)
	goto L3
L2:
	;
	v30 = int32(392)
	goto L3
L3:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v30)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))) = uint8(v32)
	if v32 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v36)
	return int32(0)
L5:
	;
	goto L6
L6:
	;
	v43 = v26 & int32(255)
	if v25|base.B2i32(base.Ui32(v43) < base.Ui32(int32(3))) != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v47 = int32(2)
	goto L9
L8:
	;
	v47 = int32(4)
	goto L9
L9:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v47)
	switch l2 {
	case 0:
		v318 = l2
		goto L10
	case 1:
		goto L11
	default:
		goto L12
	}
L10:
	;
	return v318
L11:
	;
	v318 = int32(-501)
	goto L10
L12:
	;
	v49 = int32(3)
	v50 = base.B2i32(v23 == v49)
	v58 = v50 & base.B2i32(base.Ui32(v49) < base.Ui32(v43))
	v63 = int32(0)
	v67 = int32(-501)
	v68 = v32
	v73 = v47
	goto L13
L13:
	;
	v79 = l1 + v63
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1, 1))))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	if v81 == int32(8) {
		goto L19
	} else {
		goto L20
	}
L14:
	;
	v318 = v292
	goto L10
L15:
	;
	if base.Ui32(v63+int32(3)) < base.Ui32(l2) {
		v63 = v63 + int32(2)
		v67 = v292
		v68 = v293
		v73 = v298
		goto L13
	} else {
		goto L73
	}
L16:
	;
	if l3 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L17:
	;
	v125 = v68 & int32(255)
	if v125 == int32(1) {
		goto L35
	} else {
		goto L36
	}
L18:
	;
	v115 = int32(9)
	v116 = int32(6)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1028, 4)))
	if v117 != int32(2140104148) {
		v122 = v115
		v123 = v116
		goto L17
	} else {
		goto L32
	}
L19:
	;
	if v80&int32(255) == int32(7) {
		goto L18
	} else {
		goto L22
	}
L20:
	;
	v101 = v80
	v102 = v81
	goto L21
L21:
	;
	if base.Ui32(v102&int32(255)) < base.Ui32(v47) {
		v292 = v67
		v293 = v68
		v298 = v73
		goto L15
	} else {
		goto L29
	}
L22:
	;
	v95 = base.B2i32(base.Ui32((v80-int32(9))&int32(255)) < base.Ui32(int32(3)))
	if base.Ui32((v80-int32(9))&int32(255)) < base.Ui32(int32(3)) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v96 = v80 - int32(5)
	goto L25
L24:
	;
	v96 = v80
	goto L25
L25:
	;
	if base.Ui32((v80-int32(9))&int32(255)) < base.Ui32(int32(3)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v99 = int32(10)
	goto L28
L27:
	;
	v99 = int32(8)
	goto L28
L28:
	;
	v101 = v99
	v102 = v96
	goto L21
L29:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1028, 4)))
	if v106 != int32(2140104148) {
		v122 = v101
		v123 = v102
		goto L17
	} else {
		goto L30
	}
L30:
	;
	v111 = int32(9)
	if v101&int32(255) != v111 {
		v292 = v67
		v293 = v68
		v298 = v73
		goto L15
	} else {
		goto L31
	}
L31:
	;
	v143 = v111
	v144 = v102
	v146 = int32(1)
	goto L16
L32:
	;
	v143 = v115
	v144 = v116
	v146 = int32(1)
	goto L16
L33:
	;
	v143 = v122
	v144 = v123
	v146 = int32(0)
	goto L16
L34:
	;
	if base.B2i32(v129 != int32(8))&v58 != 0 {
		v292 = v67
		v293 = v68
		v298 = v73
		goto L15
	} else {
		goto L40
	}
L35:
	;
	v129 = v122 & int32(255)
	if v58|base.B2i32(v129 == int32(8)) != 0 {
		goto L34
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	if v122&int32(255) == v125 {
		goto L33
	} else {
		goto L39
	}
L38:
	;
	goto L37
L39:
	;
	v292 = v67
	v293 = v68
	v298 = v73
	goto L15
L40:
	;
	goto L33
L41:
	;
	if v146 != 0 {
		goto L53
	} else {
		goto L54
	}
L42:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v149 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 116, 4)))
	if v153 == int32(0) {
		v292 = v67
		v293 = v68
		v298 = v73
		goto L15
	} else {
		goto L46
	}
L44:
	;
	v156 = v149
	goto L45
L45:
	;
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 2, 2))))
	if v157 == int32(0) {
		v292 = v67
		v293 = v68
		v298 = v73
		goto L15
	} else {
		goto L47
	}
L46:
	;
	v156 = v153
	goto L45
L47:
	;
	if v157 == int32(1) {
		v292 = v67
		v293 = v68
		v298 = v73
		goto L15
	} else {
		goto L48
	}
L48:
	;
	v167 = int32(304)
	goto L49
L49:
	;
	v184 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v156)), 0, 2))))
	v185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 2))))
	if v184 == v185 {
		goto L41
	} else {
		goto L51
	}
L50:
	;
	v292 = v67
	v293 = v68
	v298 = v73
	goto L15
L51:
	;
	if base.Ui32(v167-int32(301)) < base.Ui32(v157) {
		v167 = v167 + int32(2)
		goto L49
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v144)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))) = uint8(v143)
	return int32(0)
L54:
	;
	goto L55
L55:
	;
	if v29|base.B2i32(v143&int32(255) != int32(3)) == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v226 = (v144 - int32(2)) & int32(255)
	if base.Ui32(int32(4)) < base.Ui32(v226) {
		v292 = v67
		v293 = v68
		v298 = v73
		goto L15
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	if base.Ui32(int32(4)) < base.Ui32((v144-int32(2))&int32(255)) {
		v292 = v67
		v293 = v68
		v298 = v73
		goto L15
	} else {
		goto L62
	}
L59:
	;
	if int32(base.Ui32(int32(29))>>(uint(v226)%32))&int32(1) == int32(0) {
		v292 = v67
		v293 = v68
		v298 = v73
		goto L15
	} else {
		goto L60
	}
L60:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+int32(15919476))), 0, 1))))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	if v237 != v238&int32(-4) {
		v292 = v67
		v293 = v68
		v298 = v73
		goto L15
	} else {
		goto L61
	}
L61:
	;
	v242 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))) = uint8(v242)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v144)
	return int32(0)
L62:
	;
	if v67 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v292 = int32(0)
	v293 = v281
	v298 = v282
	goto L15
L64:
	;
	v255 = int32(255)
	if base.Ui32(v73&v255) < base.Ui32(v144&v255) {
		v281 = v68
		v282 = v73
		goto L63
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	if v50&base.B2i32(v43 == v49) == int32(0) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	goto L66
L68:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))) = uint8(v143)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v144)
	v281 = v143
	v282 = v144
	goto L63
L69:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v262&int32(768) != int32(256) {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v268 = v144 & int32(255)
	if base.Ui32(int32(6)) < base.Ui32(v268) {
		v292 = v67
		v293 = v68
		v298 = v73
		goto L15
	} else {
		goto L71
	}
L71:
	;
	if int32(1)<<(uint(v268)%32)&int32(116) == int32(0) {
		v292 = v67
		v293 = v68
		v298 = v73
		goto L15
	} else {
		goto L72
	}
L72:
	;
	goto L68
L73:
	;
	goto L14
}
