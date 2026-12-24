package tns

import (
	"encoding/binary"

	"github.com/xo/oracle/internal/config"
)

// type AcceptPacket Packet
type AcceptPacket struct {
	Packet
	buffer []byte
}

func (pck *AcceptPacket) bytes() []byte {
	output := pck.Packet.bytes()
	binary.BigEndian.PutUint16(output[8:], pck.sessionCtx.Version)
	binary.BigEndian.PutUint16(output[10:], pck.sessionCtx.Options)
	if pck.sessionCtx.Version < 315 {
		binary.BigEndian.PutUint16(output[12:], uint16(pck.sessionCtx.SessionDataUnit))
		binary.BigEndian.PutUint16(output[14:], uint16(pck.sessionCtx.TransportDataUnit))
	} else {
		binary.BigEndian.PutUint32(output[32:], pck.sessionCtx.SessionDataUnit)
		binary.BigEndian.PutUint32(output[36:], pck.sessionCtx.TransportDataUnit)
	}

	binary.BigEndian.PutUint16(output[16:], pck.sessionCtx.hisOne)
	binary.BigEndian.PutUint16(output[18:], uint16(len(pck.buffer)))
	binary.BigEndian.PutUint16(output[20:], pck.dataOffset)
	output[22] = pck.sessionCtx.ACFL0
	output[23] = pck.sessionCtx.ACFL1
	// s
	output = append(output, pck.buffer...)
	return output
}

func newAcceptPacketFromData(packetData []byte, config *config.ConnectionConfig) *AcceptPacket {
	if len(packetData) < 32 {
		return nil
	}
	reconAddStart := int(binary.BigEndian.Uint16(packetData[28:]))
	reconAddLen := int(binary.BigEndian.Uint16(packetData[30:]))
	reconAdd := ""
	if reconAddStart != 0 && reconAddLen != 0 && len(packetData) >= reconAddStart+reconAddLen {
		reconAdd = string(packetData[reconAddStart:(reconAddStart + reconAddLen)])
	}
	// servers speaking TNS versions below 315 (e.g. Oracle 11g) send a 32-byte
	// accept packet without the fast-auth negotiation flags at bytes [41:45]
	negOptions2 := uint32(0)
	if len(packetData) >= 45 {
		negOptions2 = binary.BigEndian.Uint32(packetData[41:])
	}
	pck := AcceptPacket{
		sessionCtx: &SessionContext{
			connConfig:          config,
			SID:                 nil,
			Version:             binary.BigEndian.Uint16(packetData[8:]),
			LoVersion:           0,
			Options:             0,
			NegotiatedOptions:   binary.BigEndian.Uint16(packetData[10:]),
			OurOne:              0,
			hisOne:              binary.BigEndian.Uint16(packetData[16:]),
			ReconAddr:           reconAdd,
			ACFL0:               packetData[22],
			ACFL1:               packetData[23],
			NegotiatedOptions2:  negOptions2,
			SessionDataUnit:     uint32(binary.BigEndian.Uint16(packetData[12:])),
			TransportDataUnit:   uint32(binary.BigEndian.Uint16(packetData[14:])),
			UsingAsyncReceivers: false,
			IsNTConnected:       false,
			OnBreakReset:        false,
			GotReset:            false,
		},
		dataOffset: binary.BigEndian.Uint16(packetData[20:]),
		length:     uint32(len(packetData)),
		packetType: PacketType(packetData[4]),
		flag:       packetData[5],
	}
	pck.sessionCtx.FastAuthEnabled = pck.sessionCtx.NegotiatedOptions2&0x10000000 != 0
	pck.sessionCtx.EODDAFlagEnabled = pck.sessionCtx.NegotiatedOptions2&0x2000000 != 0
	if int(pck.dataOffset) > len(packetData) {
		return nil
	}
	pck.buffer = packetData[int(pck.dataOffset):]
	if pck.sessionCtx.Version >= 319 && pck.length >= (45+16) {
		pck.sessionCtx.UUID = packetData[45 : 45+16]
	}
	if pck.sessionCtx.Version >= 315 {
		if len(packetData) < 40 {
			return nil
		}
		pck.sessionCtx.SessionDataUnit = binary.BigEndian.Uint32(packetData[32:])
		pck.sessionCtx.TransportDataUnit = binary.BigEndian.Uint32(packetData[36:])
	}
	if (pck.flag & 1) > 0 {
		pck.length -= 16
		pck.sessionCtx.SID = packetData[int(pck.length):]
	}
	if pck.sessionCtx.TransportDataUnit < pck.sessionCtx.SessionDataUnit {
		pck.sessionCtx.SessionDataUnit = pck.sessionCtx.TransportDataUnit
	}
	// WriteRPC sends dataUnitReserve bytes less than the unit in each packet,
	// so a unit that is not longer never sends anything
	if pck.sessionCtx.SessionDataUnit <= dataUnitReserve {
		return nil
	}
	if binary.BigEndian.Uint16(packetData[18:]) != uint16(len(pck.buffer)) {
		return nil
	}
	return &pck
}
