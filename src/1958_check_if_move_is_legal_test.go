package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t,
		checkMove(
			[][]byte{
				[]byte("...B...."),
				[]byte("...W...."),
				[]byte("...W...."),
				[]byte("...W...."),
				[]byte("WBB.WWWB"),
				[]byte("...B...."),
				[]byte("...B...."),
				[]byte("...W...."),
			},
			4,
			3,
			'B',
		),
		true,
	)
}

func TestExample2(t *testing.T) {
	checkEqual(t,
		checkMove(
			[][]byte{
				[]byte("........"),
				[]byte(".B..W..."),
				[]byte("..W....."),
				[]byte("...WB..."),
				[]byte("........"),
				[]byte("....BW.."),
				[]byte("......W."),
				[]byte(".......B"),
			},
			4,
			4,
			'W',
		),
		false,
	)
}
