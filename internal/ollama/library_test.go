package ollama

import "testing"

const libSample = `<a href="/library/qwen3.8" class="group w-full space-y-5">
<span class="group-hover:underline truncate">qwen3.8</span>
<p class="max-w-lg break-words text-neutral-800 text-md">Qwen3.8 delivers gains &amp; more.</p>
<span  class="inline-flex bg-indigo-50 px-2 text-indigo-600 sm:text-[13px]">vision</span>
<span  class="inline-flex bg-indigo-50 px-2 text-indigo-600 sm:text-[13px]">thinking</span>
<span  class="inline-flex rounded-md bg-[#ddf4ff] px-2 text-blue-600 sm:text-[13px]">27b</span>
<span  class="inline-flex rounded-md bg-[#ddf4ff] px-2 text-blue-600 sm:text-[13px]">270m</span>
<span class="flex items-center" title="Nov 8, 2026 12:42 AM UTC">
</a><a href="/library/tiny" class="x"><p class="max-w-lg b">Small one.</p></a>`

func TestParseLibrary(t *testing.T) {
	l := ParseLibrary(libSample)
	if len(l) != 2 || l[0].Name != "qwen3.8" || l[0].Note != "Qwen3.8 delivers gains & more." {
		t.Fatalf("parsed %+v", l)
	}
	if len(l[0].Caps) != 2 || l[0].Caps[1] != "thinking" || len(l[0].Sizes) != 2 || l[0].Sizes[1] != "270m" || l[0].Updated != "Nov 8, 2026" {
		t.Fatalf("details %+v", l[0])
	}
	if l[0].EstGB[0] != 16.7 || l[0].EstGB[1] != 0.2 {
		t.Fatalf("sizes %v", l[0].EstGB)
	}
	if EstGB("e4b") != 2.5 || EstGB("latest") != 0 {
		t.Fatal("size guesses")
	}
}
