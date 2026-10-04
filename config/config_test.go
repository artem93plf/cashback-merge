package config_test

import (
	"cashbackmerge/config"
	"math/big"
	"reflect"
	"testing"
)

func TestParseRat(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want *big.Rat
	}{
		{
			name: "парсит правильное значение",
			s:    "123",
			want: big.NewRat(123, 1),
		},
		{
			name: "парсит правильное значение с десятичными знаками",
			s:    "123.456",
			want: big.NewRat(123456, 1000),
		},
		{
			name: "парсит правильное значение с десятичными знаками и нулевыми цифрами",
			s:    "0.000",
			want: big.NewRat(0, 1),
		},
		{
			name: "парсит неправильное значение",
			s:    "abc",
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := config.ParseRat(tt.s)
			if err != nil {
				if tt.want != nil {
					t.Errorf("parseRat() error = %v, wantErr %v", err, tt.want)
				}
				return
			}
			if got.Cmp(tt.want) != 0 {
				t.Errorf("parseRat() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseCashback(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
	}{
		{
			name: "парсит правильное значение",
			s:    "123",
			want: 123,
		},
		{
			name: "парсит правильное значение с десятичными знаками и нулевыми цифрами",
			s:    "0.000",
			want: 0,
		},
		{
			name: "парсит неправильное значение",
			s:    "abc",
			want: 0,
		},
		{
			name: "парсит неправильное отрицательное значение",
			s:    "-123",
			want: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := config.ParseCashback(tt.s)
			if err != nil {
				if tt.want != 0 {
					t.Errorf("parseCashback() error = %v, wantErr %v", err, tt.want)
				}
				return
			}
			if got != tt.want {
				t.Errorf("parseCashback() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		want    *config.Config
		wantErr bool
	}{
		{
			name: "загружает корректную конфигурацию",
			path: "../testdata/config.json",
			want: &config.Config{
				MovesLimit: 10,
				SpawnRules: []config.SpawnRule{
					{
						Cashback:    "1",
						Probability: "0.5",
					},
					{
						Cashback:    "2",
						Probability: "0.5",
					},
				},
				MaxRewardCashback:    "2",
				MaxRewardAllowedRate: "0.5",
				Rewards: []config.Reward{
					{
						Cashback: "1",
						Level:    1,
					},
					{
						Cashback: "2",
						Level:    2,
					},
				},
			},
			wantErr: false,
		},
		{
			name:    "загружает некорректную конфигурацию",
			path:    "../testdata/config-invalid.json",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "файл не существует",
			path:    "non-existent-file.json",
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := config.Load(tt.path)
			if err != nil != tt.wantErr {
				t.Errorf("Load() error = %v", err)
				return
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Load() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  *config.Config
		wantErr bool
	}{
		{
			name: "валидирует корректную конфигурацию",
			config: &config.Config{
				MovesLimit: 10,
				SpawnRules: []config.SpawnRule{
					{
						Cashback:    "1",
						Probability: "0.5",
					},
					{
						Cashback:    "2",
						Probability: "0.5",
					},
				},
				MaxRewardCashback:    "2",
				MaxRewardAllowedRate: "0.5",
				Rewards: []config.Reward{
					{
						Cashback: "1",
						Level:    1,
					},
					{
						Cashback: "2",
						Level:    2,
					},
				},
			},
			wantErr: false,
		},
		{
			name: "валидирует корректную конфигурацию с неправильным cashback",
			config: &config.Config{
				MovesLimit: 10,
				SpawnRules: []config.SpawnRule{
					{
						Cashback:    "a",
						Probability: "0.5",
					},
					{
						Cashback:    "b",
						Probability: "0.5",
					},
				},
				MaxRewardCashback:    "2",
				MaxRewardAllowedRate: "0.5",
				Rewards: []config.Reward{
					{
						Cashback: "1",
						Level:    1,
					},
					{
						Cashback: "2",
						Level:    2,
					},
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := config.Validate(tt.config); (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
