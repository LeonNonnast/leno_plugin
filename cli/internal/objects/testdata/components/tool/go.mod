module example.com/x/tool

go 1.23

require (
	example.com/x/lib v0.0.0 // lokal
	example.com/fremd v1.2.3
)

replace example.com/x/lib => ../lib
