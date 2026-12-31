package ast

import "math"

// serializeMng writes every place of a manager and the objects in them, so that every
// gid stays valid after deserializing. See docs/ObjectModel.md.
func serializeMng[Element any, Gid ~int64](encoder *serializeEncoder, objects []*Element, gids []Gid, freeIndexes []uint32, objectEncode func(element *Element) error) error {
	encoder.serializeEncoderUint(uint64(len(objects)))
	encoder.serializeEncoderLength(len(freeIndexes), freeIndexes == nil)
	for _, index := range freeIndexes {
		encoder.serializeEncoderUint(uint64(index))
	}
	for index, element := range objects {
		encoder.serializeEncoderUint(uint64(gids[index]) >> 32 & serializeGidGenerationLast)
		encoder.serializeEncoderBool(element != nil)
		if element != nil {
			if err := objectEncode(element); err != nil {
				return err
			}
		}
	}
	return nil
}

// serializeGidGenerationLast is the last generation of every gid. A free place is in the
// list of free indexes unless its gid has this generation.
const serializeGidGenerationLast = 0x00FFFFFF

// deserializeMng reads the three lists that serializeMng wrote and checks that they
// agree as they do after the calls of a manager.
func deserializeMng[Element any, Gid ~int64](decoder *serializeDecoder, subject serializeName, gidMake func(generation uint32, index uint32) Gid, objectDecode func(element *Element)) ([]*Element, []Gid, []uint32) {
	count := decoder.serializeDecoderUint()
	freeCount := decoder.serializeDecoderLength(1)
	if decoder.serializeDecoderError != nil {
		return nil, nil, nil
	}
	// Each place takes at least two bytes and a free index one.
	if count > math.MaxUint32 || count > uint64(decoder.serializeDecoderRemaining()/2) || uint64(max(freeCount, 0)) > count {
		decoder.serializeDecoderFailNamed(serializeFailureMngCounts, subject, count, max(freeCount, 0))
		return nil, nil, nil
	}
	var freeIndexes []uint32
	if freeCount >= 0 {
		freeIndexes = make([]uint32, freeCount)
	}
	free := make([]bool, count)
	for i := range freeIndexes {
		index := decoder.serializeDecoderUint32()
		if uint64(index) >= count || free[index] {
			decoder.serializeDecoderFailNamed(serializeFailureMngFreeSlot, subject, index, count)
			return nil, nil, nil
		}
		freeIndexes[i], free[index] = index, true
	}
	objects, gids := make([]*Element, count), make([]Gid, count)
	for index := range objects {
		generation := decoder.serializeDecoderUint32()
		live := decoder.serializeDecoderBool()
		if decoder.serializeDecoderError != nil {
			return nil, nil, nil
		}
		if generation == 0 || generation > serializeGidGenerationLast || live && generation == serializeGidGenerationLast {
			decoder.serializeDecoderFailNamed(serializeFailureMngGeneration, subject, index, generation)
			return nil, nil, nil
		}
		if free[index] != (!live && generation < serializeGidGenerationLast) {
			decoder.serializeDecoderFailNamed(serializeFailureMngLive, subject, index)
			return nil, nil, nil
		}
		gids[index] = gidMake(generation, uint32(index))
		if live {
			objects[index] = new(Element)
			objectDecode(objects[index])
		}
	}
	return objects, gids, freeIndexes
}
