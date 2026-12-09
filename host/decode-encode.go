package main

import (
	"encoding/binary"
	"fmt"
	"io"
)

var byteOrder binary.ByteOrder = binary.LittleEndian

func post(msg []byte, writer io.Writer) error {
	// Post message length in native byte order
	header := make([]byte, 4)
	byteOrder.PutUint32(header, (uint32)(len(msg)))
	if n, err := writer.Write(header); err != nil || n != len(header) {
		return err
	}

	// Post message body
	if n, err := writer.Write(msg); err != nil || n != len(msg) {
		return err
	}
	return nil
}

func receive(reader io.Reader) ([]byte, error) {
	// Read message length in native byte order
	var length uint32
	if err := binary.Read(reader, byteOrder, &length); err != nil {
		return nil, err
	}

	// A wiki is never this big: a wrong length would only make the host allocate it
	if length > 1<<30 {
		return nil, fmt.Errorf("message too long: %d bytes", length)
	}

	// Read message body
	received := make([]byte, length)
	if _, err := io.ReadFull(reader, received); err != nil {
		return nil, err
	}
	return received, nil
}
