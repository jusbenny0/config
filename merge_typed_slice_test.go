package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"dario.cat/mergo"
	"github.com/gookit/config/v2"
	"github.com/gookit/config/v2/ini"
	"github.com/gookit/config/v2/toml"
	"github.com/gookit/config/v2/yaml"
	"github.com/gookit/goutil/x/assert"
)

func newMixedFormatConfig(opts ...config.OptionFn) *config.Config {
	c := config.New("test").WithOptions(opts...)
	c.AddDriver(ini.Driver)
	c.AddDriver(toml.Driver)
	c.AddDriver(yaml.Driver)
	return c
}

func TestLoadFiles_overrideListFromOtherFormat(t *testing.T) {
	iniText := "tags[] = a\ntags[] = b\n[app]\nhosts[] = one\n"
	yamlText := "tags: [c]\napp:\n  hosts: [two, 3]\n"

	dir := t.TempDir()
	iniFile := filepath.Join(dir, "base.ini")
	yamlFile := filepath.Join(dir, "local.yaml")
	assert.NoErr(t, os.WriteFile(iniFile, []byte(iniText), 0o644))
	assert.NoErr(t, os.WriteFile(yamlFile, []byte(yamlText), 0o644))

	t.Run("yaml over ini", func(t *testing.T) {
		c := newMixedFormatConfig()
		assert.NoErr(t, c.LoadFiles(iniFile, yamlFile))
		assert.Eq(t, []string{"c"}, c.Strings("tags"))
		assert.Eq(t, []string{"two", "3"}, c.Strings("app.hosts"))
		assert.NoErr(t, c.ReloadFiles())
		assert.Eq(t, []string{"c"}, c.Strings("tags"))
	})

	t.Run("ini over yaml", func(t *testing.T) {
		c := newMixedFormatConfig()
		assert.NoErr(t, c.LoadFiles(yamlFile, iniFile))
		assert.Eq(t, []string{"a", "b"}, c.Strings("tags"))
		assert.Eq(t, []string{"one"}, c.Strings("app.hosts"))
	})

	t.Run("json over toml tables", func(t *testing.T) {
		c := newMixedFormatConfig()
		assert.NoErr(t, c.LoadStrings(config.Toml, "[[servers]]\nhost = 'one'\n[[servers]]\nhost = 'two'\n"))
		assert.NoErr(t, c.LoadStrings(config.JSON, `{"servers":[{"host":"three"}]}`))
		assert.Eq(t, "three", c.String("servers.0.host"))
		assert.False(t, c.Exists("servers.1"))
	})
}

func TestLoadData_mixedSliceTypes(t *testing.T) {
	t.Run("keep the caller's data", func(t *testing.T) {
		src := map[string]any{"tags": []string{"b"}, "app": map[string]any{"ids": []int{2}}}
		c := config.New("test")
		assert.NoErr(t, c.LoadStrings(config.JSON, `{"tags":["a"],"app":{"ids":[1]}}`))
		assert.NoErr(t, c.LoadData(src))
		assert.Eq(t, []string{"b"}, c.Strings("tags"))
		assert.Eq(t, []int{2}, c.Ints("app.ids"))
		assert.Eq(t, map[string]any{"tags": []string{"b"}, "app": map[string]any{"ids": []int{2}}}, src)
	})

	t.Run("append slice", func(t *testing.T) {
		c := newMixedFormatConfig(func(opts *config.Options) {
			opts.MergeOptions = append(opts.MergeOptions, mergo.WithAppendSlice)
		})
		assert.NoErr(t, c.LoadStrings(config.Ini, "tags[] = a\n"))
		assert.NoErr(t, c.LoadStrings(config.Yaml, "tags: [b]\n"))
		assert.NoErr(t, c.LoadStrings(config.Ini, "tags[] = c\n"))
		assert.Eq(t, []string{"a", "b", "c"}, c.Strings("tags"))
	})

	t.Run("no type check", func(t *testing.T) {
		c := config.New("test").WithOptions(func(opts *config.Options) {
			opts.MergeOptions = []func(*mergo.Config){mergo.WithOverride}
		})
		assert.NoErr(t, c.LoadStrings(config.JSON, `{"tags":["a"]}`))
		assert.NoErr(t, c.LoadData(map[string]any{"tags": []string{"b"}}))
		assert.Eq(t, []string{"b"}, c.Get("tags"))
	})

	t.Run("slice deep copy", func(t *testing.T) {
		c := config.New("test").WithOptions(func(opts *config.Options) {
			opts.MergeOptions = append(opts.MergeOptions, mergo.WithSliceDeepCopy)
		})
		assert.NoErr(t, c.LoadData(map[string]any{"servers": []map[string]any{{"host": "one", "port": 1}}}))
		assert.NoErr(t, c.LoadStrings(config.JSON, `{"servers":[{"host":"two"}]}`))
		assert.Eq(t, []map[string]any{{"host": "two", "port": 1}}, c.Get("servers"))
	})

	t.Run("different typed slices", func(t *testing.T) {
		c := config.New("test")
		assert.NoErr(t, c.LoadData(map[string]any{"ids": []int{1}}))
		assert.Err(t, c.LoadData(map[string]any{"ids": []string{"b"}}))
		assert.Eq(t, []int{1}, c.Get("ids"))
	})
}
