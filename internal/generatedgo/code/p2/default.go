package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___default_handler(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	switch l0 - int32(1) {
	case 0, 1, 8, 9, 11, 12, 13, 14, 15, 25, 26, 28, 29:
		v61 = m.G0
		v63 = v61 - int32(16)
		m.G0 = v63
		v66 = int32(8953664)
		if base.Ui32(int32(-64)) <= base.Ui32(l0-int32(65)) {
			v71 = l0
			v72 = v66
			for {
				v73 = F_strlen(m, v72)
				mBase = m.M
				v75 = int32(1)
				v76 = v73 + v72 + v75
				v78 = v71 - v75
				if v78 != 0 {
					v71 = v78
					v72 = v76
					continue
				} else {
					break
				}
				break
			}
			v80 = v76
		} else {
			v80 = v66
		}
		v81 = F___lctrans_cur(m, v80)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = v81
		v85 = F_fprintf(m, int32(18128576), int32(8935653), v63)
		mBase = m.M
		v86 = m.ExcPending
		if v86 != 0 {
			return
		} else {
			F_abort(m)
			mBase = m.M
			v88 = m.ExcPending
			if v88 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	case 2, 3, 4, 5, 6, 7, 10, 23, 24, 30:
		v5 = m.G0
		v7 = v5 - int32(16)
		m.G0 = v7
		v10 = int32(8953664)
		if base.Ui32(int32(-64)) <= base.Ui32(l0-int32(65)) {
			v15 = l0
			v16 = v10
			for {
				v17 = F_strlen(m, v16)
				mBase = m.M
				v19 = int32(1)
				v20 = v17 + v16 + v19
				v22 = v15 - v19
				if v22 != 0 {
					v15 = v22
					v16 = v20
					continue
				} else {
					break
				}
				break
			}
			v24 = v20
		} else {
			v24 = v10
		}
		v25 = F___lctrans_cur(m, v24)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v25
		v29 = F_fprintf(m, int32(18128576), int32(8935694), v7)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return
		} else {
			F_abort(m)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	default:
		return
	case 18, 19, 20, 21:
		v33 = m.G0
		v35 = v33 - int32(16)
		m.G0 = v35
		v38 = int32(8953664)
		if base.Ui32(int32(-64)) <= base.Ui32(l0-int32(65)) {
			v43 = l0
			v44 = v38
			for {
				v45 = F_strlen(m, v44)
				mBase = m.M
				v47 = int32(1)
				v48 = v45 + v44 + v47
				v50 = v43 - v47
				if v50 != 0 {
					v43 = v50
					v44 = v48
					continue
				} else {
					break
				}
				break
			}
			v52 = v48
		} else {
			v52 = v38
		}
		v53 = F___lctrans_cur(m, v52)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v53
		v57 = F_fprintf(m, int32(18128576), int32(8935619), v35)
		mBase = m.M
		v58 = m.ExcPending
		if v58 != 0 {
			return
		} else {
			F_abort(m)
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
