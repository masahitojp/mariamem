package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_RAND_bytes(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l0 == v3 {
		v122 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v122
L2:
	;
	if l1 < int32(0) {
		v122 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = F___pthread_mutex_lock(m, int32(18995868))
	mBase = m.M
	if v19 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v20 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v20 = int32(-106)
	goto L7
L6:
	;
	v20 = int32(0)
	goto L7
L7:
	;
	goto L4
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995892, 0, 4)))
	if v24 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
	if v48 != 0 {
		goto L25
	} else {
		goto L26
	}
L11:
	;
	v44 = F___pthread_mutex_unlock(m, int32(18995868))
	mBase = m.M
	goto L21
L12:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	if v27 == int32(0) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v30 = m.T0[v27].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(0)
L15:
	;
	v38 = F___pthread_mutex_unlock(m, int32(18995868))
	mBase = m.M
	goto L17
L16:
	;
	v122 = v30
	goto L1
L17:
	;
	goto L19
L19:
	;
	goto L16
L20:
	;
	goto L10
L21:
	;
	goto L23
L23:
	;
	goto L20
L24:
	;
	v73 = int32(base.Ui32(l1) >> (uint(int32(16)) % 32))
	if v73 != 0 {
		goto L45
	} else {
		goto L46
	}
L25:
	;
	v53 = F___pthread_mutex_lock(m, int32(18995844))
	mBase = m.M
	goto L29
L26:
	;
	goto L27
L27:
	;
	v66 = F_wc_InitRng(m, v10)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L14
	} else {
		goto L40
	}
L28:
	;
	if v53 != 0 {
		v122 = int32(0)
		goto L1
	} else {
		goto L32
	}
L29:
	;
	goto L31
L31:
	;
	goto L28
L32:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
	if v56 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v70 = int32(1)
	v71 = int32(18995684)
	goto L24
L34:
	;
	goto L35
L35:
	;
	v63 = F___pthread_mutex_unlock(m, int32(18995844))
	mBase = m.M
	goto L37
L36:
	;
	goto L27
L37:
	;
	goto L39
L39:
	;
	goto L36
L40:
	;
	if v66 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v122 = int32(0)
	goto L1
L42:
	;
	goto L43
L43:
	;
	v70 = v3
	v71 = v10
	goto L24
L44:
	;
	if v70 != 0 {
		goto L60
	} else {
		goto L61
	}
L45:
	;
	v76 = l0
	v80 = v73
	goto L48
L46:
	;
	v90 = l0
	v91 = l1
	goto L47
L47:
	;
	if v91 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L48:
	;
	v84 = F_wc_RNG_GenerateBlock(m, v71, v76, int32(65536))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L14
	} else {
		goto L50
	}
L49:
	;
	v90 = v87
	v91 = l1 & int32(65535)
	goto L47
L50:
	;
	if v84 != 0 {
		v108 = v84
		goto L44
	} else {
		goto L51
	}
L51:
	;
	v87 = v76 + int32(65536)
	v89 = v80 - int32(1)
	if v89 != 0 {
		v76 = v87
		v80 = v89
		goto L48
	} else {
		goto L52
	}
L52:
	;
	goto L49
L53:
	;
	v108 = int32(1)
	goto L44
L54:
	;
	goto L55
L55:
	;
	v101 = F_wc_RNG_GenerateBlock(m, v71, v90, v91)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L14
	} else {
		goto L56
	}
L56:
	;
	if base.Ui32(v101) <= base.Ui32(int32(1)) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v105 = int32(1)
	goto L59
L58:
	;
	v105 = v101
	goto L59
L59:
	;
	v108 = v105
	goto L44
L60:
	;
	v116 = F___pthread_mutex_unlock(m, int32(18995844))
	mBase = m.M
	goto L64
L61:
	;
	goto L62
L62:
	;
	v118 = F_wc_FreeRng(m, v10)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L14
	} else {
		goto L67
	}
L63:
	;
	v122 = v108
	goto L1
L64:
	;
	goto L66
L66:
	;
	goto L63
L67:
	;
	v122 = v108
	goto L1
}
