package packageloader

// ListElementContainedCheckFof reports whether list holds element.
func ListElementContainedCheckFof[Element comparable](list []Element, element Element) bool {
	for _, elem := range list {
		if elem == element {
			return true
		}
	}
	return false
}

// DuplicatesRemove returns list without its repeated elements, in order.
func DuplicatesRemove[Element comparable](list []Element) []Element {
	var newList []Element
	for _, elem := range list {
		if !ListElementContainedCheckFof(newList, elem) {
			newList = append(newList, elem)
		}
	}
	return newList
}
