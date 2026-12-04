package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN23ha_innobase_inplace_ctx15set_shared_dataERK25inplace_alter_handler_ctx(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int64
	_ = v8
	var v10 int32
	_ = v10
	var v11, v11__h uint64
	_, _ = v11, v11__h
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v3 != int32(-1) {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v6)
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v8
		v10 = int32(88)
		base.Simd_p_fx147(m, l1, l0)
	} else {
	}
	return
}
func F__ZN23ha_innobase_inplace_ctxC2ERP14row_prebuilt_tPP12dict_index_tmPP14dict_foreign_tmS8_mbP16mem_block_info_tP12dict_table_tPPKcmyybby(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int64, l14 int64, l15 int32, l16 int32, l17 int64) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int64
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v93 int64
	_ = v93
	var v94 int64
	_ = v94
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v106 int64
	_ = v106
	var v108 int32
	_ = v108
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int64
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	v9 = l8
	v16 = l15
	v21 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16874328)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	v27 = F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t(m, int32(0), v26, l9, v25)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = l9
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v9)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l7
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l6
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l5
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l4
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v27
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1464, 4)))
		v46 = F__Z21innobase_trx_allocateP3THD(m, v45)
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v46
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
			v51 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = l12
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l11
			v55 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = v55
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = l10
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v50
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1464, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v51)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = l13
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v55
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = l14
			if l14 == v55 {
				v101 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v101)
				v106 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8))) = v106
				v108 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))) = uint8(v108)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v108
				v112, v112__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(136), v112, v112__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v108
				v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 40, 4)))
				v122 = int32(1023)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = int32(base.Ui32(v119)>>(uint(int32(10))%32)) & v122
				v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4)))
				v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v127
				v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
				v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 68, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v131
				v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
				v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 64, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v135
				v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 92, 4)))
				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v140
				v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
				v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 92, 4)))
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 32, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v145 & v122
				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
				v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 92, 4)))
				v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 32, 4)))
				v153 = int32(20)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = int32(base.Ui32(v152)>>(uint(v153)%32)) & v122
				v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
				v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = int32(base.Ui32(v160)>>(uint(v153)%32)) & v122
				v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
				v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 56, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v168
				v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
				v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))) = uint8(v16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v108
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v172
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 8))) = v106
				v180 = l0 + int32(212)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v180
				v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619276, 0, 4)))
				if l17 == v106 {
					v187 = v183
				} else {
					v187 = base.I32_wrap_i64(l17)
				}
				if l16 != 0 {
					v189 = v187
				} else {
					v189 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v189
				v192 = l0 + int32(208)
				v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
				F__Z21trx_start_for_ddl_lowP5trx_t(m, v193)
				mBase = m.M
				v195 = m.ExcPending
				if v195 != 0 {
					v196 = int32(m.ExcTag)
					v197 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v21
					v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
					if v200 != 0 {
						v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
						F__ZNSt3__26__treeINS_12__value_typeIjP10dict_col_tEENS_19__map_value_compareIjS4_NS_4lessIjEELb1EEENS_9allocatorIS4_EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m, v192, v201)
						mBase = m.M
						v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4)))
						F__ZNSt3__26__treeINS_12__value_typeIjP10dict_col_tEENS_19__map_value_compareIjS4_NS_4lessIjEELb1EEENS_9allocatorIS4_EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m, v192, v203)
						mBase = m.M
						F___wrap_free(m, v200)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v196)
						m.ExcVals[0] = uint64(v197)
						m.ExcPending = 1
					}
					return
				} else {
					return
				}
			} else {
				if v62 == int32(0) {
					v101 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v101)
					v106 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8))) = v106
					v108 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))) = uint8(v108)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v108
					v112, v112__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l0, int32(136), v112, v112__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v108
					v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 40, 4)))
					v122 = int32(1023)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = int32(base.Ui32(v119)>>(uint(int32(10))%32)) & v122
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4)))
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 52, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v127
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 68, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v131
					v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
					v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 64, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v135
					v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
					v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 92, 4)))
					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v140
					v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
					v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 92, 4)))
					v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 32, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v145 & v122
					v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
					v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 92, 4)))
					v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 32, 4)))
					v153 = int32(20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = int32(base.Ui32(v152)>>(uint(v153)%32)) & v122
					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
					v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = int32(base.Ui32(v160)>>(uint(v153)%32)) & v122
					v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
					v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 56, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v168
					v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
					v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))) = uint8(v16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v108
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v172
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 8))) = v106
					v180 = l0 + int32(212)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v180
					v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619276, 0, 4)))
					if l17 == v106 {
						v187 = v183
					} else {
						v187 = base.I32_wrap_i64(l17)
					}
					if l16 != 0 {
						v189 = v187
					} else {
						v189 = int32(0)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v189
					v192 = l0 + int32(208)
					v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
					F__Z21trx_start_for_ddl_lowP5trx_t(m, v193)
					mBase = m.M
					v195 = m.ExcPending
					if v195 != 0 {
						v196 = int32(m.ExcTag)
						v197 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v21
						v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
						if v200 != 0 {
							v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
							F__ZNSt3__26__treeINS_12__value_typeIjP10dict_col_tEENS_19__map_value_compareIjS4_NS_4lessIjEELb1EEENS_9allocatorIS4_EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m, v192, v201)
							mBase = m.M
							v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4)))
							F__ZNSt3__26__treeINS_12__value_typeIjP10dict_col_tEENS_19__map_value_compareIjS4_NS_4lessIjEELb1EEENS_9allocatorIS4_EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m, v192, v203)
							mBase = m.M
							F___wrap_free(m, v200)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v196)
							m.ExcVals[0] = uint64(v197)
							m.ExcPending = 1
						}
						return
					} else {
						return
					}
				} else {
					v74 = l0 + int32(100)
					v76 = l0 + int32(96)
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 2120, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v77
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 2116, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = v79
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
					if base.B2i32(base.Ui32(v81) < base.Ui32(int32(2)))&base.B2i32(base.Ui32(v84) <= base.Ui32(int32(1))) == int32(0) {
						v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
						v94 = F__Z21innobase_next_autoincyyyyy(m, l13, int64(1), base.I64_extend_i32_u(v84), base.I64_extend_i32_u(v81), v93)
						mBase = m.M
						v95 = m.ExcPending
						if v95 != 0 {
							return
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v94
							v106 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8))) = v106
							v108 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))) = uint8(v108)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v108
							v112, v112__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l0, int32(136), v112, v112__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v108
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 40, 4)))
							v122 = int32(1023)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = int32(base.Ui32(v119)>>(uint(int32(10))%32)) & v122
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4)))
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 52, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v127
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 68, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v131
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 64, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v135
							v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 92, 4)))
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v140
							v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
							v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 92, 4)))
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 32, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v145 & v122
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
							v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 92, 4)))
							v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 32, 4)))
							v153 = int32(20)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = int32(base.Ui32(v152)>>(uint(v153)%32)) & v122
							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
							v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = int32(base.Ui32(v160)>>(uint(v153)%32)) & v122
							v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
							v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 56, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v168
							v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
							v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))) = uint8(v16)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v108
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v172
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 8))) = v106
							v180 = l0 + int32(212)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v180
							v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619276, 0, 4)))
							if l17 == v106 {
								v187 = v183
							} else {
								v187 = base.I32_wrap_i64(l17)
							}
							if l16 != 0 {
								v189 = v187
							} else {
								v189 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v189
							v192 = l0 + int32(208)
							v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
							F__Z21trx_start_for_ddl_lowP5trx_t(m, v193)
							mBase = m.M
							v195 = m.ExcPending
							if v195 != 0 {
								v196 = int32(m.ExcTag)
								v197 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v21
								v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
								if v200 != 0 {
									v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
									F__ZNSt3__26__treeINS_12__value_typeIjP10dict_col_tEENS_19__map_value_compareIjS4_NS_4lessIjEELb1EEENS_9allocatorIS4_EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m, v192, v201)
									mBase = m.M
									v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4)))
									F__ZNSt3__26__treeINS_12__value_typeIjP10dict_col_tEENS_19__map_value_compareIjS4_NS_4lessIjEELb1EEENS_9allocatorIS4_EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m, v192, v203)
									mBase = m.M
									F___wrap_free(m, v200)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v196)
									m.ExcVals[0] = uint64(v197)
									m.ExcPending = 1
								}
								return
							} else {
								return
							}
						}
					} else {
						if l13 != int64(0) {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(1)
						}
						v106 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8))) = v106
						v108 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))) = uint8(v108)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v108
						v112, v112__h = 0x0, 0x0
						base.Simd_p_v128_store(m, l0, int32(136), v112, v112__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v108
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 40, 4)))
						v122 = int32(1023)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = int32(base.Ui32(v119)>>(uint(int32(10))%32)) & v122
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4)))
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 52, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v127
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 68, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v131
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 64, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v135
						v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
						v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 92, 4)))
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v140
						v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 92, 4)))
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 32, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v145 & v122
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
						v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 92, 4)))
						v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 32, 4)))
						v153 = int32(20)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = int32(base.Ui32(v152)>>(uint(v153)%32)) & v122
						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = int32(base.Ui32(v160)>>(uint(v153)%32)) & v122
						v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
						v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 56, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v168
						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
						v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))) = uint8(v16)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v108
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v172
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 8))) = v106
						v180 = l0 + int32(212)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v180
						v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619276, 0, 4)))
						if l17 == v106 {
							v187 = v183
						} else {
							v187 = base.I32_wrap_i64(l17)
						}
						if l16 != 0 {
							v189 = v187
						} else {
							v189 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v189
						v192 = l0 + int32(208)
						v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
						F__Z21trx_start_for_ddl_lowP5trx_t(m, v193)
						mBase = m.M
						v195 = m.ExcPending
						if v195 != 0 {
							v196 = int32(m.ExcTag)
							v197 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v21
							v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
							if v200 != 0 {
								v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
								F__ZNSt3__26__treeINS_12__value_typeIjP10dict_col_tEENS_19__map_value_compareIjS4_NS_4lessIjEELb1EEENS_9allocatorIS4_EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m, v192, v201)
								mBase = m.M
								v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4)))
								F__ZNSt3__26__treeINS_12__value_typeIjP10dict_col_tEENS_19__map_value_compareIjS4_NS_4lessIjEELb1EEENS_9allocatorIS4_EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m, v192, v203)
								mBase = m.M
								F___wrap_free(m, v200)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v196)
								m.ExcVals[0] = uint64(v197)
								m.ExcPending = 1
							}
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
func F__ZN23ha_innodb_binlog_readerD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16875576)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1336, 4)))
	if v7 == int32(0) {
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v11 == int32(0) {
		} else {
			v15 = F_malloc_usable_size(m, v7)
			mBase = m.M
			v18 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v15))
		}
	}
	F_dlfree(m, v7)
	mBase = m.M
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v20 != l0+int32(144) {
		F_my_free(m, v20)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			F__ZN19binlog_chunk_readerD2Ev(m, l0+int32(40))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16875908)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v40)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			}
		}
	} else {
		F__ZN19binlog_chunk_readerD2Ev(m, l0+int32(40))
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16875908)
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v40)
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		}
	}
}
