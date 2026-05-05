package main

import (
	"strings"
	"testing"
)

func TestContains(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		seq     []byte
		want    bool
		wantErr bool
	}{
		{
			name:    "пустая_последовательность",
			data:    "hello world",
			seq:     []byte{},
			want:    true,
			wantErr: false,
		},
		{
			name:    "последовательность_в_начале",
			data:    "hello world",
			seq:     []byte("hello"),
			want:    true,
			wantErr: false,
		},
		{
			name:    "последовательность_в_середине",
			data:    "hello world",
			seq:     []byte("llo w"),
			want:    true,
			wantErr: false,
		},
		{
			name:    "последовательность_в_конце",
			data:    "hello world",
			seq:     []byte("world"),
			want:    true,
			wantErr: false,
		},
		{
			name:    "последовательности_нет",
			data:    "hello world",
			seq:     []byte("xyz"),
			want:    false,
			wantErr: false,
		},
		{
			name:    "последовательность_больше_данных",
			data:    "hi",
			seq:     []byte("hello"),
			want:    false,
			wantErr: false,
		},
		{
			name:    "последовательность_через_границу_буфера",
			data:    strings.Repeat("a", 4000) + "target" + strings.Repeat("b", 100),
			seq:     []byte("target"),
			want:    true,
			wantErr: false,
		},
		{
			name:    "последовательность_на_границе_буфера",
			data:    strings.Repeat("x", 4095) + "yz",
			seq:     []byte("xyz"),
			want:    true,
			wantErr: false,
		},
		{
			name:    "одиночный_символ",
			data:    "abc",
			seq:     []byte("b"),
			want:    true,
			wantErr: false,
		},
		{
			name:    "повторяющиеся_символы",
			data:    "aaaaaa",
			seq:     []byte("aaa"),
			want:    true,
			wantErr: false,
		},
		{
			name:    "бинарные_данные",
			data:    string([]byte{0x00, 0x01, 0x02, 0x03, 0x04}),
			seq:     []byte{0x02, 0x03},
			want:    true,
			wantErr: false,
		},
		{
			name:    "нулевые_байты",
			data:    string([]byte{0x00, 0x00, 0x00}),
			seq:     []byte{0x00, 0x00},
			want:    true,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := strings.NewReader(tt.data)
			got, err := Contains(r, tt.seq)

			if (err != nil) != tt.wantErr {
				t.Errorf("Contains() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("Contains() = %v, want %v", got, tt.want)
			}
		})
	}
}
