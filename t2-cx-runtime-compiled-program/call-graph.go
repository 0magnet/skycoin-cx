package ir

// CallGraph is the graph of the OpcodeCall instructions of an image,
// decision D144 and docs/llvm-compiler-optimization-specifications/0004. The slices are indexed by function
// id. A function in a cycle calls itself, or calls a function that calls it
// back. CallGraphCycleCalls are the calls that close a cycle, one per cycle
// at least, in the order a depth first walk from the entries finds them.
//
// CallGraphDepthOf, CallGraphStackOf and CallGraphNext hold for a function
// whose CallGraphReachesCycle is false: the most calls in progress below
// it, the stack bytes it needs with its callees, its frame and the frame or
// library block of its deepest call, and the callee on its deepest chain or
// CxIrImageFunctionIndexNone. CallGraphBounded says that no entry reaches a cycle, and
// then CallGraphDepth, CallGraphChain and CallGraphStack are the same for
// the whole program, the stack from address 0 as the entries run.
type CallGraph struct {
	CallGraphCycle        []bool
	CallGraphCycleCalls   []CallSite
	CallGraphReachesCycle []bool
	CallGraphDepthOf      []uint32
	CallGraphStackOf      []uint32
	CallGraphNext         []uint32
	CallGraphBounded      bool
	CallGraphDepth        uint32
	CallGraphChain        []uint32
	CallGraphStack        uint32
}

// CallGraphBuild returns the call graph of image.
func CallGraphBuild(image *CxIrImage) CallGraph {
	count := len(image.CxIrImageFunctions)
	graph := CallGraph{
		CallGraphCycle:        make([]bool, count),
		CallGraphReachesCycle: make([]bool, count),
		CallGraphDepthOf:      make([]uint32, count),
		CallGraphStackOf:      make([]uint32, count),
		CallGraphNext:         make([]uint32, count),
	}
	walk := callGraphWalk{
		image:   image,
		graph:   &graph,
		index:   make([]uint32, count),
		low:     make([]uint32, count),
		onStack: make([]bool, count),
		walking: make([]bool, count),
	}
	starts := make([]uint32, 0, count+2)
	for _, entry := range [...]uint32{image.CxIrImageEntryInit, image.CxIrImageEntryMain} {
		if entry != CxIrImageFunctionIndexNone {
			starts = append(starts, entry)
		}
	}
	for funcIndex := range image.CxIrImageFunctions {
		starts = append(starts, uint32(funcIndex))
	}
	for _, funcIndex := range starts {
		if walk.index[funcIndex] == 0 {
			walk.visit(funcIndex)
		}
	}
	graph.CallGraphBounded = true
	for _, entry := range [...]uint32{image.CxIrImageEntryInit, image.CxIrImageEntryMain} {
		if entry != CxIrImageFunctionIndexNone && graph.CallGraphReachesCycle[entry] {
			graph.CallGraphBounded = false
		}
	}
	if !graph.CallGraphBounded {
		return graph
	}
	chainStart := CxIrImageFunctionIndexNone
	if init := image.CxIrImageEntryInit; init != CxIrImageFunctionIndexNone {
		chainStart = init
		graph.CallGraphDepth = graph.CallGraphDepthOf[init]
		graph.CallGraphStack = graph.CallGraphStackOf[init]
	}
	if main := image.CxIrImageEntryMain; main != CxIrImageFunctionIndexNone {
		if chainStart == CxIrImageFunctionIndexNone || graph.CallGraphDepthOf[main] > graph.CallGraphDepth {
			chainStart = main
			graph.CallGraphDepth = graph.CallGraphDepthOf[main]
		}
		// main runs past the frame of *init, as vm runs it.
		mainFrame := uint32(0)
		if init := image.CxIrImageEntryInit; init != CxIrImageFunctionIndexNone {
			mainFrame = image.CxIrImageFunctions[init].CxIrFunctionFrameSizeBytes
		}
		graph.CallGraphStack = max(graph.CallGraphStack, mainFrame+graph.CallGraphStackOf[main])
	}
	for funcIndex := chainStart; funcIndex != CxIrImageFunctionIndexNone; funcIndex = graph.CallGraphNext[funcIndex] {
		graph.CallGraphChain = append(graph.CallGraphChain, funcIndex)
	}
	return graph
}
