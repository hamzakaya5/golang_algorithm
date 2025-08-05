func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
    var int counter = 1
    var int sum = 0
    mystruct = l1
    print(mystruct)
    for mystruct != nil {
        sum += l1.Val * counter
        mystruct = mystruct.Next
        counter++
    }
    counter = 0
    mystruct = l2
    for mystruct != nil {
        sum += l2.Val * counter
        mystruct = mystruct.Next