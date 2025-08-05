/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
package main

type ListNode struct {
	Val  int
	Next *ListNode
}

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	var counter int = 1
	var sum int = 0
	mystruct := l1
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
		counter++
	}

	var sumList ListNode
	for sum != 0 {
		kalan := sum % 10
		sum /= 10

		sumList.Val = kalan
		sumList.Next = new(ListNode)
	}
	return &sumList
}
