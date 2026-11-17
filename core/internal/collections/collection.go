package collections

import "slices"

type Collection []*PageSummary

func (collection Collection) Offset(count int) Collection {
	return collection.Slice(count, len(collection))
}

func (collection Collection) Limit(count int) Collection {
	return collection.Slice(0, count)
}

func (collection Collection) Slice(start int, end int) Collection {
	start = min(max(start, 0), len(collection))
	end = min(max(end, start), len(collection))

	return collection[start:end]
}

func (collection Collection) Reverse() Collection {
	reversed := slices.Clone(collection)
	slices.Reverse(reversed)
	return reversed
}
