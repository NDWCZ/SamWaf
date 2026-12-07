package cccounter

import (
	"testing"
	"unsafe"
)

// TestCounterAtomicFieldsAligned 保证 64 位原子字段是 8 字节对齐的。
//
// 32 位平台（arm/armv7）上 Go 只保证「分配对象的第一个字」64 位对齐；
// 如果这些 int64 前面排了 4 字节字段，偏移会变成 268 / 276 这种非 8 倍数，
// atomic.AddInt64 / LoadInt64 会直接 panic（internal/runtime/atomic.panicUnaligned），
// 而且 panic 发生在持有分片锁 sh.mu 的时候，锁被永久带走，表现为全站请求挂死。
func TestCounterAtomicFieldsAligned(t *testing.T) {
	var c Counter
	offsets := map[string]uintptr{
		"totalKeys":     unsafe.Offsetof(c.totalKeys),
		"maxKeys":       unsafe.Offsetof(c.maxKeys),
		"degradedCount": unsafe.Offsetof(c.degradedCount),
		"evictedCount":  unsafe.Offsetof(c.evictedCount),
		"rejectedCount": unsafe.Offsetof(c.rejectedCount),
	}
	for name, off := range offsets {
		if off%8 != 0 {
			t.Fatalf("%s 的偏移是 %d，不是 8 的倍数：32 位平台上 atomic 操作会 panic 并卡死分片锁", name, off)
		}
	}
}
