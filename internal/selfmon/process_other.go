//go:build !linux

package selfmon

func (r *readings) readOS(*Process) {}
