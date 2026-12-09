package charset

import (
	"encoding/binary"
	"unicode/utf16"
	"unsafe"
)

// AL16UTF16 is the ID of the charset UTF-16, big endian, which is the
// national charset of most databases.
const AL16UTF16 = 2000

type Converter struct {
	LangID    int
	CharWidth int
	eReplace  int
	dReplace  int
	dBuffer   []int
	dBuffer2  []int
	eBuffer   map[int]int
	leading   map[int]int
}

func MaxBytesPerChar(charsetID int) int {
	switch charsetID {
	case 0x33D, 0x348, 0x34D, 0x34E, 0x352, 0x353, 0x35D, 0x361, 0x362, 0x363, 0x364, 0x3E0:
		return 3 // TLBConv12Byte
	case 0x340, 0x342, 0x344, 0x346:
		return 3 // TLBConvSJIS
	case 0x33E, 0x33F, 0x345:
		return 4 // TLBConvJAEUC
	case 0x35C, 0x35F:
		return 4 // TLBConvZHTEUC
	case 0x341, 0x343, 0x34A, 0x355, 0x360:
		return 4 // TLBConvShift
	case 0x354:
		return 3 // TLBConvGBK
	case 870:
		fallthrough
	case 871:
		return 3
	case 872:
		fallthrough
	case 873:
		return 4
	case 2000:
		fallthrough
	case 2002:
		return 2
	default:
		return 1
	}
}

func (conv *Converter) Clone() *Converter {
	return &Converter{
		LangID:    conv.LangID,
		CharWidth: conv.CharWidth,
		eReplace:  conv.eReplace,
		dReplace:  conv.dReplace,
		dBuffer:   conv.dBuffer,
		dBuffer2:  conv.dBuffer2,
		eBuffer:   conv.eBuffer,
		leading:   conv.leading,
	}
}

func (conv *Converter) Encode(input string) []byte {
	if len(input) == 0 {
		return nil
	}
	temp := utf16.Encode([]rune(input))
	switch conv.LangID {
	case 870:
		fallthrough
	case 871:
		fallthrough
	case 872:
		fallthrough
	case 873: // 32bit utf-8
		// utf-8 encoding
		return []byte(input)
	case 2000:
		output := make([]byte, 0, len(temp)*2)
		for x := range temp {
			tempbyte := []byte{0, 0}
			binary.BigEndian.PutUint16(tempbyte, temp[x])
			output = append(output, tempbyte...)
		}
		return output
	case 2002:
		output := make([]byte, 0, len(temp)*2)
		for x := range temp {
			tempbyte := []byte{0, 0}
			binary.LittleEndian.PutUint16(tempbyte, temp[x])
			output = append(output, tempbyte...)
		}
		return output
	default:
		if conv.eBuffer == nil {
			return []byte(input)
		}
		output := make([]byte, 0, len(temp))
		var replacement []byte
		// a character outside the BMP is in no table, and takes one
		// replacement. go-ora read the UTF-16 of the text, and gave it two,
		// sijms/go-ora#786
		for _, r := range input {
			if ch, ok := conv.eBuffer[int(r)]; ok {
				output = appendChar(output, ch)
				continue
			}
			if replacement == nil {
				replacement = conv.replacement()
			}
			output = append(output, replacement...)
		}
		return output
	}
}

// appendChar appends the bytes of ch, a character of the charset.
func appendChar(output []byte, ch int) []byte {
	switch {
	case ch < 0x100:
		return append(output, uint8(ch))
	case ch < 0x10000:
		return append(output, uint8(ch>>8), uint8(ch))
	}
	return append(output, uint8(ch>>24), uint8(ch>>16), uint8(ch>>8), uint8(ch))
}

// replacement returns the bytes that stand for a character that the charset
// lacks: its own character for the replacement of the table, which is
// U+FFFD in every table, or for '?', which is 0x3F in ASCII and 0x6F in
// EBCDIC. go-ora wrote the low byte of U+FFFD, 0xFD, which is a character
// of most charsets and half of one in JA16EUC, sijms/go-ora#773.
func (conv *Converter) replacement() []byte {
	for _, r := range []int{conv.eReplace, '?'} {
		if ch, ok := conv.eBuffer[r]; ok {
			return appendChar(nil, ch)
		}
	}
	return []byte{'?'}
}

func (conv *Converter) toUnicodeChar(ch, leading int) int {
	index1, index2 := (ch>>8)&0xFF+leading, ch&0xFF
	char1 := conv.dBuffer[index1]
	if char1 == 0xFFFF {
		return conv.dReplace
	}
	output := conv.dBuffer2[char1+index2]
	if output == 0xFFFF {
		return conv.dReplace
	}
	return output
}

func (conv *Converter) Decode(input []byte) string {
	if len(input) == 0 {
		return ""
	}
	switch conv.LangID {
	case 870:
		fallthrough
	case 871:
		fallthrough
	case 872:
		fallthrough
	case 873:
		// utf-8 encoding
		return BytesToString(input)
	case 2000:
		index := 0
		var inputData []byte
		if len(input)%2 > 0 {
			inputData = make([]byte, len(input))
			copy(inputData, input)
			input = append(inputData, 0)
		}
		output := make([]uint16, len(input)/2)
		for index < len(input) {
			output[index/2] = binary.BigEndian.Uint16(input[index : index+2])
			index += 2
		}
		return string(utf16.Decode(output))
	case 2002:
		index := 0
		var inputData []byte
		if len(input)%2 > 0 {
			inputData = make([]byte, len(input))
			copy(inputData, input)
			input = append(inputData, 0)
		}
		output := make([]uint16, len(input)/2)
		for index < len(input) {
			output[index/2] = binary.LittleEndian.Uint16(input[index : index+2])
			index += 2
		}
		return string(utf16.Decode(output))
	case 0x341, 0x343, 0x34A, 0x355, 0x360: // TLBConvShift
		index := 0
		result := 0
		output := make([]uint16, 0, len(input))
		shiftIn := true
		for index < len(input) {
			if input[index] == 15 {
				shiftIn = true
				continue
			} else if input[index] == 14 {
				shiftIn = false
				continue
			}
			if shiftIn {
				result = int(input[index])
				index++
			} else {
				if index+1 >= len(input) {
					return string(input)
				}
				result = int(binary.BigEndian.Uint16(input[index:]))
				index += 2
			}
			char := conv.toUnicodeChar(result, 0)
			if uint(char) > 0xFFFF {
				output = append(output, uint16(char>>16))
			}
			output = append(output, uint16(char))
		}
		return string(utf16.Decode(output))
	case 0x35C, 0x35F: // TLBConvZHTEUC
		index := 0
		result := 0
		output := make([]uint16, 0, len(input))
		for index < len(input) {
			leading := 0
			result = int(input[index])
			if result > 127 {
				if index+1 >= len(input) {
					return string(input)
				}
				result = int(binary.BigEndian.Uint16(input[index:]))
				for key, value := range conv.leading {
					if result == key {
						leading = value
						if index+2 >= len(input) {
							return string(input)
						}
						result = int(binary.BigEndian.Uint32(input[index:]))
						index += 2
						break
					}
				}
				index++
			}
			index++
			char := conv.toUnicodeChar(result, leading)
			if uint(char) > 0xFFFF {
				output = append(output, uint16(char>>16))
			}
			output = append(output, uint16(char))
		}
		return string(utf16.Decode(output))
	case 0x33D, 0x348, 0x34D, 0x34E, 0x352, 0x353, 0x35D, 0x361, 0x362, 0x363, 0x364, 0x3E0: // TLBConv12Byte
		index := 0
		result := 0
		output := make([]uint16, 0, len(input))
		for index < len(input) {
			result = int(input[index])
			if result > 127 {
				if index+1 >= len(input) {
					return string(input)
				}
				result = int(binary.BigEndian.Uint16(input[index:]))
				index++
			}
			index++
			char := conv.toUnicodeChar(result, 0)
			if uint(char) > 0xFFFF {
				output = append(output, uint16(char>>16))
			}
			output = append(output, uint16(char))
		}
		return string(utf16.Decode(output))
	case 0x354: // TLBConvGBK
		index := 0
		result := 0
		output := make([]uint16, 0, len(input))
		for index < len(input) {
			result = int(input[index])
			if result > 128 {
				if index+1 >= len(input) {
					return string(input)
				}
				result = int(binary.BigEndian.Uint16(input[index:]))
				index++
			}
			index++
			char := conv.toUnicodeChar(result, 0)
			if uint(char) > 0xFFFF {
				output = append(output, uint16(char>>16))
			}
			output = append(output, uint16(char))
		}
		return string(utf16.Decode(output))
	case 0x33E, 0x33F, 0x345: // TLBConvJAEUC
		index := 0
		result := 0
		output := make([]uint16, 0, len(input))
		for index < len(input) {
			leading := 0
			result = int(input[index])
			if result == 0x8F {
				leading = 0x100
				index++
			}
			if result > 0x7F {
				if index+1 >= len(input) {
					return string(input)
				}
				result = int(binary.BigEndian.Uint16(input[index:]))
				index++
			}
			index++
			char := conv.toUnicodeChar(result, leading)
			if uint(char) > 0xFFFF {
				output = append(output, uint16(char>>16))
			}
			output = append(output, uint16(char))
		}
		return string(utf16.Decode(output))
	case 0x340, 0x342, 0x344, 0x346: // TLBConvSJIS
		index := 0
		result := 0
		output := make([]uint16, 0, len(input))
		for index < len(input) {
			result = int(input[index])
			if result > 223 || result > 127 && result < 161 {
				if index+1 >= len(input) {
					return string(input)
				}
				result = int(binary.BigEndian.Uint16(input[index:]))
				index++
			}
			index++
			char := conv.toUnicodeChar(result, 0)
			if uint(char) > 0xFFFF {
				output = append(output, uint16(char>>16))
			}
			output = append(output, uint16(char))
		}
		return string(utf16.Decode(output))
	default:
		if conv.dBuffer == nil {
			return string(input)
		}
		output := make([]uint16, len(input))
		for x := 0; x < len(input); x++ {
			index := int(input[x])
			if index >= len(conv.dBuffer) {
				output[x] = uint16(conv.dReplace)
			} else {
				output[x] = uint16(conv.dBuffer[input[x]])
				// change number to byte
				if output[x] == 0xFFFF {
					output[x] = uint16(conv.dReplace)
				}
			}

		}
		return string(utf16.Decode(output))
	}
}

func BytesToString(b []byte) string {
	return *(*string)(unsafe.Pointer(&b))
}
