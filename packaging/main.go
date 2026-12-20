// Command packaging combines two Go Mach-O files into a universal application ZIP.
package main

import (
	"archive/zip"
	"bytes"
	"debug/macho"
	"encoding/binary"
	"fmt"
	"os"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func read(path string) []byte { b, err := os.ReadFile(path); check(err); return b }

func main() {
	const align = 1 << 14
	fat := make([]byte, align)
	put := binary.BigEndian.PutUint32
	put(fat, 0xcafebabe)
	put(fat[4:], 2)
	for i, arch := range []string{"amd64", "arm64"} {
		data := read(".build/mac-" + arch)
		file, err := macho.NewFile(bytes.NewReader(data))
		check(err)
		if file.Type != macho.TypeExec || file.Cpu != []macho.Cpu{macho.CpuAmd64, macho.CpuArm64}[i] {
			panic(arch)
		}
		for len(fat)%align != 0 {
			fat = append(fat, 0)
		}
		h := fat[8+20*i:]
		put(h, uint32(file.Cpu))
		put(h[4:], file.SubCpu)
		put(h[8:], uint32(len(fat)))
		put(h[12:], uint32(len(data)))
		put(h[16:], 14)
		fat = append(fat, data...)
	}
	parsed, err := macho.NewFatFile(bytes.NewReader(fat))
	check(err)
	for _, arch := range parsed.Arches {
		fmt.Println(arch.Cpu, arch.Size)
	}
	out, err := os.Create("Listok-macOS.zip")
	check(err)
	z := zip.NewWriter(out)
	add := func(name string, mode os.FileMode, data []byte) {
		h := zip.FileHeader{Name: "Listok.app/Contents/" + name, Method: zip.Deflate}
		h.SetMode(mode)
		w, err := z.CreateHeader(&h)
		check(err)
		_, err = w.Write(data)
		check(err)
	}
	add("MacOS/Listok", 0755, fat)
	add("Info.plist", 0644, read("packaging/Info.plist"))
	add("Resources/Notices.txt", 0644, read("Notices.txt"))
	check(z.Close())
	check(out.Close())
	archive, err := zip.OpenReader(out.Name())
	check(err)
	defer archive.Close()
	for _, f := range archive.File {
		fmt.Println(f.Name, f.Mode())
		r, err := f.Open()
		check(err)
		var buf bytes.Buffer
		_, err = buf.ReadFrom(r)
		check(err)
		check(r.Close())
		if f.Name == "Listok.app/Contents/MacOS/Listok" && (!bytes.Equal(buf.Bytes(), fat) || f.Mode().Perm() != 0755) {
			panic("invalid executable")
		}
	}
}
