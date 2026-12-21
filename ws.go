package djonggo

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"strings"
)

const wsAcceptGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// RFC 6455 WebSocket frame opcodes.
const (
	WSOpcodeContinuation byte = 0x0
	WSOpcodeText         byte = 0x1
	WSOpcodeBinary       byte = 0x2
	WSOpcodeClose        byte = 0x8
	WSOpcodePing         byte = 0x9
	WSOpcodePong         byte = 0xA
)

// ComputeWSAcceptKey computes the RFC 6455 Sec-WebSocket-Accept header value
// from a client Sec-WebSocket-Key using SHA-1 and base64.
func ComputeWSAcceptKey(key string) string {
	sum := sha1.Sum([]byte(strings.TrimSpace(key) + wsAcceptGUID))
	return base64.StdEncoding.EncodeToString(sum[:])
}

// EncodeWSFrame encodes payload into a single unmasked final RFC 6455 WebSocket
// frame with the given opcode.
func EncodeWSFrame(payload []byte, opcode byte) []byte {
	n := len(payload)
	finOp := byte(0x80) | (opcode & 0x0f)

	var header []byte
	switch {
	case n < 126:
		header = []byte{finOp, byte(n)}
	case n <= 65535:
		header = make([]byte, 4)
		header[0] = finOp
		header[1] = 126
		binary.BigEndian.PutUint16(header[2:4], uint16(n))
	default:
		header = make([]byte, 10)
		header[0] = finOp
		header[1] = 127
		binary.BigEndian.PutUint64(header[2:10], uint64(n))
	}

	frame := make([]byte, len(header)+n)
	copy(frame, header)
	copy(frame[len(header):], payload)
	return frame
}

// DecodeWSFrame decodes a single RFC 6455 WebSocket frame, supporting both
// masked client frames and unmasked server frames.
func DecodeWSFrame(data []byte) (opcode byte, payload []byte, err error) {
	if len(data) < 2 {
		return 0, nil, errors.New("websocket frame too short")
	}

	opcode = data[0] & 0x0f
	masked := (data[1] & 0x80) != 0
	length := uint64(data[1] & 0x7f)
	offset := 2

	switch length {
	case 126:
		if len(data) < offset+2 {
			return 0, nil, errors.New("websocket frame missing 16-bit length")
		}
		length = uint64(binary.BigEndian.Uint16(data[offset : offset+2]))
		offset += 2
	case 127:
		if len(data) < offset+8 {
			return 0, nil, errors.New("websocket frame missing 64-bit length")
		}
		length = binary.BigEndian.Uint64(data[offset : offset+8])
		offset += 8
	}

	var maskKey []byte
	if masked {
		if len(data) < offset+4 {
			return 0, nil, errors.New("websocket frame missing mask key")
		}
		maskKey = data[offset : offset+4]
		offset += 4
	}

	if uint64(len(data)-offset) < length {
		return 0, nil, errors.New("websocket frame payload truncated")
	}

	payload = make([]byte, length)
	copy(payload, data[offset:offset+int(length)])
	if masked {
		for i := range payload {
			payload[i] ^= maskKey[i%4]
		}
	}
	return opcode, payload, nil
}
