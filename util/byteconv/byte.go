package byteconv

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"unsafe"
)

func Int32ToBytes(n int32) []byte {
	bytesBuffer := bytes.NewBuffer([]byte{})
	_ = binary.Write(bytesBuffer, binary.BigEndian, n)
	return bytesBuffer.Bytes()
}

func Int64ToBytes(i int64) []byte {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, uint64(i))
	return buf
}

func BytesToInt32(b []byte) int32 {
	bytesBuffer := bytes.NewBuffer(b)
	var x int32
	_ = binary.Read(bytesBuffer, binary.BigEndian, &x)
	return x
}

func Str2Bytes(s string) []byte {
	x := (*[2]uintptr)(unsafe.Pointer(&s))
	h := [3]uintptr{x[0], x[1], x[1]}
	return *(*[]byte)(unsafe.Pointer(&h))
}

func Bytes2Str(b []byte) string {
	return *(*string)(unsafe.Pointer(&b))
}

func BufferDecode(buf []byte, obj any) (err error) {
	var (
		buffer *bytes.Buffer
		dc     *gob.Decoder
	)
	buffer = bytes.NewBuffer(buf)
	dc = gob.NewDecoder(buffer)
	err = dc.Decode(obj)
	return
}

func ObjEncode(obj any) (buf []byte, err error) {
	var (
		buffer  bytes.Buffer
		encoder *gob.Encoder
	)
	encoder = gob.NewEncoder(&buffer)
	err = encoder.Encode(obj)
	if err != nil {
		return
	}
	buf = buffer.Bytes()
	return
}
