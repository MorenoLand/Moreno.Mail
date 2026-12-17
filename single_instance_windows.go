//go:build windows

package main

import (
	"fmt"
	"os/exec"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var singleInstanceHandle windows.Handle

func acquireSingleInstance() bool {
	name, err := windows.UTF16PtrFromString("MorenoMail_SingleInstance")
	if err != nil {
		return true
	}
	handle, err := windows.CreateMutex(nil, false, name)
	if err == windows.ERROR_ALREADY_EXISTS {
		_ = windows.CloseHandle(handle)
		return false
	}
	if err != nil {
		return true
	}
	singleInstanceHandle = handle
	return true
}

func registerMailto(executable string) error {
	if executable == "" {
		return fmt.Errorf("executable path is empty")
	}
	command := `"` + executable + `" "%1"`
	if err := setRegistryKey(`SOFTWARE\Classes\MorenoMail.Mailto`, map[string]string{
		"":                 "URL:MailTo Protocol",
		"URL Protocol":     "",
		"FriendlyTypeName": "Moreno Mail",
	}); err != nil {
		return err
	}
	if err := setRegistryKey(`SOFTWARE\Classes\MorenoMail.Mailto\DefaultIcon`, map[string]string{"": executable}); err != nil {
		return err
	}
	if err := setRegistryKey(`SOFTWARE\Classes\MorenoMail.Mailto\shell\open\command`, map[string]string{"": command}); err != nil {
		return err
	}
	if err := setRegistryKey(`SOFTWARE\Classes\mailto`, map[string]string{
		"":                 "URL:MailTo Protocol",
		"URL Protocol":     "",
		"FriendlyTypeName": "Moreno Mail",
	}); err != nil {
		return err
	}
	if err := setRegistryKey(`SOFTWARE\Classes\mailto\DefaultIcon`, map[string]string{"": executable}); err != nil {
		return err
	}
	if err := setRegistryKey(`SOFTWARE\Classes\mailto\shell\open\command`, map[string]string{"": command}); err != nil {
		return err
	}
	if err := setRegistryKey(`SOFTWARE\RegisteredApplications`, map[string]string{"Moreno Mail": `SOFTWARE\Moreno Mail\Capabilities`}); err != nil {
		return err
	}
	if err := setRegistryKey(`SOFTWARE\Moreno Mail\Capabilities`, map[string]string{
		"ApplicationName":        "Moreno Mail",
		"ApplicationDescription": "Moreno Mail",
	}); err != nil {
		return err
	}
	if err := setRegistryKey(`SOFTWARE\Moreno Mail\Capabilities\UrlAssociations`, map[string]string{"mailto": "MorenoMail.Mailto"}); err != nil {
		return err
	}
	_ = registry.DeleteKey(registry.CURRENT_USER, `SOFTWARE\Microsoft\Windows\Shell\Associations\UrlAssociations\mailto\UserChoice`)
	return nil
}

func setRegistryKey(path string, values map[string]string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.ALL_ACCESS)
	if err != nil {
		return err
	}
	defer key.Close()
	for name, value := range values {
		if err := key.SetStringValue(name, value); err != nil {
			return err
		}
	}
	return nil
}

func openExternal(value string) {
	if value == "" {
		return
	}
	_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", value).Start()
}
