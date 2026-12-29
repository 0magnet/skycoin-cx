package hostabi

func testSumProduct(command Command) {
	a, b := command.CommandField(TestSumProductFirstNumberOffset), command.CommandField(TestSumProductSecondNumberOffset)
	command.CommandFieldSet(TestSumProductSumOffset, a+b)
	command.CommandFieldSet(TestSumProductProductOffset, a*b)
}
