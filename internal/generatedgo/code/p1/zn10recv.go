package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10recv_sys_t10parse_mmapILNS_5storeE2ELj1349024115EEENS_16parse_mtr_resultEb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int64
	_ = v96
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	v10 = m.G0
	v11 = int32(16)
	v12 = v10 - v11
	m.G0 = v12
	v14 = m.G0
	v16 = v14 - v11
	m.G0 = v16
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737188, 0, 4)))
	v22 = v19 + v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v22
	v27 = F__ZL15log_parse_startI8recv_bufEN10recv_sys_t16parse_mtr_resultERT_j(m, v16+int32(12), int32(0))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return int32(0)
	} else {
		if v27 == int32(0) {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737192, 0, 4))) = v22 - v35
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
			v41 = int32(5)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737188, 0, 4))) = v39 - v35 + v41
			v47 = F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE2EEENS_16parse_mtr_resultEPKhbm(m, v22, l0, v39-v22+v41)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return int32(0)
			} else {
				v50 = v47
				m.G0 = v16 + int32(16)
				if v50 != int32(1) {
					v135 = v50
					m.G0 = v12 + int32(16)
					return v135
				} else {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4)))
					if v58 != 0 {
						v135 = int32(1)
						m.G0 = v12 + int32(16)
						return v135
					} else {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737188, 0, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737184, 0, 4)))
						if v63 == v65 {
							v67 = int32(12288)
						} else {
							v67 = v63
						}
						v68 = v60 + v67
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v68
						v73 = F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j(m, v12+int32(12), int32(0))
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							if v73 != 0 {
								v135 = v73
								m.G0 = v12 + int32(16)
								return v135
							} else {
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737192, 0, 4))) = v68 - v77
								v81 = int32(12288)
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
								v84 = v82 + int32(5)
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737184, 0, 4)))
								v88 = v81 - v87
								v90 = v77 + v87
								if base.Ui32(v90) <= base.Ui32(v84) {
									v92 = v88
								} else {
									v92 = int32(0)
								}
								v94 = v84 + v92 - v77
								v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744032, 0, 8)))
								if v96 == base.I64_extend_i32_u(v94) {
									v99 = v81
								} else {
									v99 = v94
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737188, 0, 4))) = v99
								v103 = v82 - v68
								v107 = (v87-int32(12288))&(v103>>(uint(int32(31))%32)) + v103
								if base.Ui32(v90) <= base.Ui32(v82) {
									v110 = v88
								} else {
									v110 = int32(0)
								}
								if base.Ui32(v68) <= base.Ui32(v82+v110) {
									v128 = v68
								} else {
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737256, 0, 4)))
									v115 = v90 - v68
									if v115 != 0 {
										base.MemoryCopy(m, v114, v68, v115)
									} else {
									}
									v119 = v107 - v115 + int32(9)
									if v119 == int32(0) {
										v128 = v114
									} else {
										v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
										base.MemoryCopy(m, v114+v115, v124+int32(12288), v119)
										v128 = v114
									}
								}
								v133 = F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE2EEENS_16parse_mtr_resultEPKhbm(m, v128, l0, v107+int32(5))
								mBase = m.M
								v134 = m.ExcPending
								if v134 != 0 {
									return int32(0)
								} else {
									v135 = v133
									m.G0 = v12 + int32(16)
									return v135
								}
							}
						}
					}
				}
			}
		} else {
			v50 = v27
			m.G0 = v16 + int32(16)
			if v50 != int32(1) {
				v135 = v50
				m.G0 = v12 + int32(16)
				return v135
			} else {
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4)))
				if v58 != 0 {
					v135 = int32(1)
					m.G0 = v12 + int32(16)
					return v135
				} else {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737188, 0, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737184, 0, 4)))
					if v63 == v65 {
						v67 = int32(12288)
					} else {
						v67 = v63
					}
					v68 = v60 + v67
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v68
					v73 = F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j(m, v12+int32(12), int32(0))
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						return int32(0)
					} else {
						if v73 != 0 {
							v135 = v73
							m.G0 = v12 + int32(16)
							return v135
						} else {
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737192, 0, 4))) = v68 - v77
							v81 = int32(12288)
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							v84 = v82 + int32(5)
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737184, 0, 4)))
							v88 = v81 - v87
							v90 = v77 + v87
							if base.Ui32(v90) <= base.Ui32(v84) {
								v92 = v88
							} else {
								v92 = int32(0)
							}
							v94 = v84 + v92 - v77
							v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744032, 0, 8)))
							if v96 == base.I64_extend_i32_u(v94) {
								v99 = v81
							} else {
								v99 = v94
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737188, 0, 4))) = v99
							v103 = v82 - v68
							v107 = (v87-int32(12288))&(v103>>(uint(int32(31))%32)) + v103
							if base.Ui32(v90) <= base.Ui32(v82) {
								v110 = v88
							} else {
								v110 = int32(0)
							}
							if base.Ui32(v68) <= base.Ui32(v82+v110) {
								v128 = v68
							} else {
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737256, 0, 4)))
								v115 = v90 - v68
								if v115 != 0 {
									base.MemoryCopy(m, v114, v68, v115)
								} else {
								}
								v119 = v107 - v115 + int32(9)
								if v119 == int32(0) {
									v128 = v114
								} else {
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
									base.MemoryCopy(m, v114+v115, v124+int32(12288), v119)
									v128 = v114
								}
							}
							v133 = F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE2EEENS_16parse_mtr_resultEPKhbm(m, v128, l0, v107+int32(5))
							mBase = m.M
							v134 = m.ExcPending
							if v134 != 0 {
								return int32(0)
							} else {
								v135 = v133
								m.G0 = v12 + int32(16)
								return v135
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN10recv_sys_t10parse_mmapILNS_5storeE2ELj4036990877EEENS_16parse_mtr_resultEb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int64
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	v10 = m.G0
	v11 = int32(16)
	v12 = v10 - v11
	m.G0 = v12
	v14 = m.G0
	v16 = v14 - v11
	m.G0 = v16
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737188, 0, 4)))
	v22 = v19 + v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v22
	v27 = F__ZL15log_parse_startI8recv_bufEN10recv_sys_t16parse_mtr_resultERT_j(m, v16+int32(12), int32(8))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return int32(0)
	} else {
		if v27 == int32(0) {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737192, 0, 4))) = v22 - v35
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737188, 0, 4))) = v39 - v35 + int32(13)
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737256, 0, 4)))
			v46 = v39 - v22
			v48 = v46 + int32(9)
			if v48 != 0 {
				base.MemoryCopy(m, v45, v22, v48)
			} else {
			}
			F__Z15log_decrypt_mtrPhPKh(m, v45, v45+v46)
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return int32(0)
			} else {
				v55 = F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE2EEENS_16parse_mtr_resultEPKhbm(m, v45, l0, v46+int32(13))
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					return int32(0)
				} else {
					v57 = v55
					m.G0 = v16 + int32(16)
					if v57 != int32(1) {
						v153 = v57
						m.G0 = v12 + int32(16)
						return v153
					} else {
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4)))
						if v67 != 0 {
							v153 = int32(1)
							m.G0 = v12 + int32(16)
							return v153
						} else {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737188, 0, 4)))
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737184, 0, 4)))
							if v72 == v74 {
								v76 = int32(12288)
							} else {
								v76 = v72
							}
							v77 = v69 + v76
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v77
							v82 = F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j(m, v12+int32(12), int32(8))
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								if v82 != 0 {
									v153 = v82
									m.G0 = v12 + int32(16)
									return v153
								} else {
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737192, 0, 4))) = v77 - v86
									v90 = int32(12288)
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
									v93 = v91 + int32(13)
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737184, 0, 4)))
									v97 = v90 - v96
									v99 = v86 + v96
									if base.Ui32(v99) <= base.Ui32(v93) {
										v101 = v97
									} else {
										v101 = int32(0)
									}
									v103 = v93 + v101 - v86
									v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744032, 0, 8)))
									if v105 == base.I64_extend_i32_u(v103) {
										v108 = v90
									} else {
										v108 = v103
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737188, 0, 4))) = v108
									v112 = v91 - v77
									v116 = (v96-int32(12288))&(v112>>(uint(int32(31))%32)) + v112
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737256, 0, 4)))
									v120 = v91 + int32(8)
									if base.Ui32(v99) <= base.Ui32(v120) {
										v123 = v97
									} else {
										v123 = int32(0)
									}
									if base.Ui32(v77) <= base.Ui32(v120+v123) {
										v127 = v116 + int32(9)
										if v127 == int32(0) {
										} else {
											base.MemoryCopy(m, v118, v77, v127)
										}
									} else {
										v131 = v99 - v77
										if v131 != 0 {
											base.MemoryCopy(m, v118, v77, v131)
										} else {
										}
										v135 = v116 - v131 + int32(9)
										if v135 == int32(0) {
										} else {
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
											base.MemoryCopy(m, v118+v131, v140+int32(12288), v135)
										}
									}
									F__Z15log_decrypt_mtrPhPKh(m, v118, v118+v116)
									mBase = m.M
									v148 = m.ExcPending
									if v148 != 0 {
										return int32(0)
									} else {
										v151 = F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE2EEENS_16parse_mtr_resultEPKhbm(m, v118, l0, v116+int32(13))
										mBase = m.M
										v152 = m.ExcPending
										if v152 != 0 {
											return int32(0)
										} else {
											v153 = v151
											m.G0 = v12 + int32(16)
											return v153
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			v57 = v27
			m.G0 = v16 + int32(16)
			if v57 != int32(1) {
				v153 = v57
				m.G0 = v12 + int32(16)
				return v153
			} else {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4)))
				if v67 != 0 {
					v153 = int32(1)
					m.G0 = v12 + int32(16)
					return v153
				} else {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737188, 0, 4)))
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737184, 0, 4)))
					if v72 == v74 {
						v76 = int32(12288)
					} else {
						v76 = v72
					}
					v77 = v69 + v76
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v77
					v82 = F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j(m, v12+int32(12), int32(8))
					mBase = m.M
					v83 = m.ExcPending
					if v83 != 0 {
						return int32(0)
					} else {
						if v82 != 0 {
							v153 = v82
							m.G0 = v12 + int32(16)
							return v153
						} else {
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737192, 0, 4))) = v77 - v86
							v90 = int32(12288)
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							v93 = v91 + int32(13)
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737184, 0, 4)))
							v97 = v90 - v96
							v99 = v86 + v96
							if base.Ui32(v99) <= base.Ui32(v93) {
								v101 = v97
							} else {
								v101 = int32(0)
							}
							v103 = v93 + v101 - v86
							v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744032, 0, 8)))
							if v105 == base.I64_extend_i32_u(v103) {
								v108 = v90
							} else {
								v108 = v103
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737188, 0, 4))) = v108
							v112 = v91 - v77
							v116 = (v96-int32(12288))&(v112>>(uint(int32(31))%32)) + v112
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737256, 0, 4)))
							v120 = v91 + int32(8)
							if base.Ui32(v99) <= base.Ui32(v120) {
								v123 = v97
							} else {
								v123 = int32(0)
							}
							if base.Ui32(v77) <= base.Ui32(v120+v123) {
								v127 = v116 + int32(9)
								if v127 == int32(0) {
								} else {
									base.MemoryCopy(m, v118, v77, v127)
								}
							} else {
								v131 = v99 - v77
								if v131 != 0 {
									base.MemoryCopy(m, v118, v77, v131)
								} else {
								}
								v135 = v116 - v131 + int32(9)
								if v135 == int32(0) {
								} else {
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
									base.MemoryCopy(m, v118+v131, v140+int32(12288), v135)
								}
							}
							F__Z15log_decrypt_mtrPhPKh(m, v118, v118+v116)
							mBase = m.M
							v148 = m.ExcPending
							if v148 != 0 {
								return int32(0)
							} else {
								v151 = F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE2EEENS_16parse_mtr_resultEPKhbm(m, v118, l0, v116+int32(13))
								mBase = m.M
								v152 = m.ExcPending
								if v152 != 0 {
									return int32(0)
								} else {
									v153 = v151
									m.G0 = v12 + int32(16)
									return v153
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN10recv_sys_t7recoverE9page_id_tP5mtr_tP7dberr_t(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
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
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int64
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int64
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int64
	_ = v86
	var v101 int32
	_ = v101
	var v105 int64
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int64
	_ = v142
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(736)
	m.G0 = v11
	v15 = base.AtomicLoad32_8u(m, int32(18737182), v4)
	if v15 == v4 {
		v192 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, l0, int32(8), int32(0), int32(9), l1, l2)
		mBase = m.M
		v193 = m.ExcPending
		if v193 != 0 {
			return int32(0)
		} else {
			v197 = v192
			m.G0 = v11 + int32(736)
			return v197
		}
	} else {
		v19 = F___pthread_mutex_lock(m, int32(18737152))
		mBase = m.M
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737244, 0, 4)))
		if v21 == int32(0) {
			v59 = F___pthread_mutex_unlock(m, int32(18737152))
			mBase = m.M
			v192 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, l0, int32(8), int32(0), int32(9), l1, l2)
			mBase = m.M
			v193 = m.ExcPending
			if v193 != 0 {
				return int32(0)
			} else {
				v197 = v192
				m.G0 = v11 + int32(736)
				return v197
			}
		} else {
			v28 = v21
			v29 = int32(18737244)
			for {
				v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 8)))
				v34 = base.B2i32(base.Ui64(v33) < base.Ui64(l0))
				if base.Ui64(v33) < base.Ui64(l0) {
					v35 = v29
				} else {
					v35 = v28
				}
				if base.Ui64(v33) < base.Ui64(l0) {
					v38 = int32(4)
				} else {
					v38 = int32(0)
				}
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v38)), 0, 4)))
				if v40 != 0 {
					v28 = v40
					v29 = v35
					continue
				} else {
					break
				}
				break
			}
			if v35 == int32(18737244) {
				v59 = F___pthread_mutex_unlock(m, int32(18737152))
				mBase = m.M
				v192 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, l0, int32(8), int32(0), int32(9), l1, l2)
				mBase = m.M
				v193 = m.ExcPending
				if v193 != 0 {
					return int32(0)
				} else {
					v197 = v192
					m.G0 = v11 + int32(736)
					return v197
				}
			} else {
				v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 8)))
				if base.Ui64(l0) < base.Ui64(v43) {
					v59 = F___pthread_mutex_unlock(m, int32(18737152))
					mBase = m.M
					v192 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, l0, int32(8), int32(0), int32(9), l1, l2)
					mBase = m.M
					v193 = m.ExcPending
					if v193 != 0 {
						return int32(0)
					} else {
						v197 = v192
						m.G0 = v11 + int32(736)
						return v197
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 732, 4))) = v35
					v47 = base.AtomicLoad32_8u(m, v35, int32(24))
					if v47 != 0 {
						v59 = F___pthread_mutex_unlock(m, int32(18737152))
						mBase = m.M
						v192 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, l0, int32(8), int32(0), int32(9), l1, l2)
						mBase = m.M
						v193 = m.ExcPending
						if v193 != 0 {
							return int32(0)
						} else {
							v197 = v192
							m.G0 = v11 + int32(736)
							return v197
						}
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 732, 4)))
						v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 25, 1))))
						if v49 != 0 {
							v60 = int32(1)
							base.AtomicStore32_8(m, v48, int32(24), v60)
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616660, 0, 4)))
							if v64 == int32(0) {
								v101 = int32(27616660)
							} else {
								v71 = v64
								v72 = int32(27616660)
								for {
									v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 8)))
									v77 = base.B2i32(base.Ui64(v76) < base.Ui64(l0))
									if base.Ui64(v76) < base.Ui64(l0) {
										v78 = v72
									} else {
										v78 = v71
									}
									if base.Ui64(v76) < base.Ui64(l0) {
										v81 = int32(4)
									} else {
										v81 = int32(0)
									}
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v81)), 0, 4)))
									if v83 != 0 {
										v71 = v83
										v72 = v78
										continue
									} else {
										break
									}
									break
								}
								if v78 == int32(27616660) {
									v101 = int32(27616660)
								} else {
									v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 8)))
									if base.Ui64(v86) <= base.Ui64(l0) {
										v101 = v78
									} else {
										v101 = int32(27616660)
									}
								}
							}
							v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 24, 8)))
							v107 = F___pthread_mutex_unlock(m, int32(18737152))
							mBase = m.M
							v109 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(0))
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
								return int32(0)
							} else {
								v116 = v11 + int32(8)
								v117 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 688, 4))) = v117
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 160, 4))) = v117
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 24, 8))) = int64(68719476736)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 4))) = v117
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 704, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 20, 4))) = v11 + int32(40)
								v132 = v11 + int32(172)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 176, 4))) = v132
								v135 = v11 + int32(180)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 168, 4))) = v135
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 164, 4))) = v135
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 172, 4))) = v132
								v139 = F__ZN10recv_sys_t11recover_lowERKNSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEER5mtr_tP11buf_block_ty(m, v11+int32(732), v116, v109, v105)
								mBase = m.M
								v140 = m.ExcPending
								if v140 != 0 {
									v141 = int32(m.ExcTag)
									v142 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									F__ZN5mtr_tD2Ev(m, v116)
									mBase = m.M
									v146 = m.ExcPending
									if v146 != 0 {
									} else {
										{
											m.ExcTag = uint32(v141)
											m.ExcVals[0] = uint64(v142)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									F__ZN5mtr_tD2Ev(m, v116)
									mBase = m.M
									v149 = m.ExcPending
									if v149 != 0 {
										return int32(0)
									} else {
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 732, 4)))
										v151 = int32(255)
										base.AtomicStore32_8(m, v150, int32(24), v151)
										switch v139 + int32(1) {
										case 0:
											v176 = int32(0)
											if l2 == v176 {
												v197 = v176
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(37)
												v197 = v176
											}
											m.G0 = v11 + int32(736)
											return v197
										case 1:
											F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v109)
											mBase = m.M
											v157 = m.ExcPending
											if v157 != 0 {
												return int32(0)
											} else {
												v192 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, l0, int32(8), int32(0), int32(9), l1, l2)
												mBase = m.M
												v193 = m.ExcPending
												if v193 != 0 {
													return int32(0)
												} else {
													v197 = v192
													m.G0 = v11 + int32(736)
													return v197
												}
											}
										default:
											v160 = base.AtomicRmwAdd32(m, v139, int32(180), int32(1))
											if base.Ui32(v160) <= base.Ui32(int32(1073741823)) {
												v164 = F___pthread_mutex_lock(m, int32(18740096))
												mBase = m.M
												v165 = int32(1)
												v167 = base.AtomicRmwSub32(m, v139, int32(180), v165)
												v169 = F__Z17buf_LRU_free_pageP10buf_page_tb(m, v139, v165)
												mBase = m.M
												v170 = m.ExcPending
												if v170 != 0 {
													return int32(0)
												} else {
													v172 = F___pthread_mutex_unlock(m, int32(18740096))
													mBase = m.M
													v176 = int32(0)
													if l2 == v176 {
														v197 = v176
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(37)
														v197 = v176
													}
													m.G0 = v11 + int32(736)
													return v197
												}
											} else {
												F__ZN5mtr_t9page_lockEP11buf_block_tm(m, l1, v139, int32(8))
												mBase = m.M
												v175 = m.ExcPending
												if v175 != 0 {
													return int32(0)
												} else {
													v197 = v139
													m.G0 = v11 + int32(736)
													return v197
												}
											}
										}
									}
								}
							}
						} else {
							v59 = F___pthread_mutex_unlock(m, int32(18737152))
							mBase = m.M
							v192 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, l0, int32(8), int32(0), int32(9), l1, l2)
							mBase = m.M
							v193 = m.ExcPending
							if v193 != 0 {
								return int32(0)
							} else {
								v197 = v192
								m.G0 = v11 + int32(736)
								return v197
							}
						}
					}
				}
			}
		}
	}
}
