package k64dec

import (
	"fmt"
	"slices"

	"github.com/pterm/pterm"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer"
	"k8s.io/client-go/kubernetes/scheme"
)

// decode the kubernetes secret from input data
func decode(data []byte) (*corev1.Secret, error) {
	decoder := serializer.NewCodecFactory(scheme.Scheme).UniversalDecoder()
	object := &corev1.Secret{}
	if err := runtime.DecodeInto(decoder, data, object); err != nil {
		return nil, fmt.Errorf("failed to decode secret: %s", err)
	}
	return object, nil
}

// PrintDecodedSecret print decoded the content of secret data
func PrintDecodedSecret(data []byte) error {
	secret, err := decode(data)
	if err != nil {
		return err
	}

	dataKeys := make([]string, 0, len(secret.Data))
	for k := range secret.Data {
		dataKeys = append(dataKeys, k)
	}
	slices.Sort(dataKeys)
	for _, k := range dataKeys {
		print(k, string(secret.Data[k]))
	}

	stringDataKeys := make([]string, 0, len(secret.StringData))
	for k := range secret.StringData {
		stringDataKeys = append(stringDataKeys, k)
	}
	slices.Sort(stringDataKeys)
	for _, k := range stringDataKeys {
		print(k, secret.StringData[k])
	}

	return nil
}

// print the key, value to console
func print(k, v string) {
	pterm.Underscore.Printfln("%s", k)
	pterm.FgGreen.Printf("%s", v)
	fmt.Println()
}
