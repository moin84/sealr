import { Suspense, lazy, useState } from "react";
import { FileUp } from "lucide-react";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";

// CodeMirror is large; load it only when the import dialog is used.
const CodeMirror = lazy(() => import("@uiw/react-codemirror"));

const MAX_FILE_BYTES = 1 << 20;

type Props = { text: string; onChange: (text: string) => void };

/** Paste .env text or choose a .env file. */
export function ImportSource({ text, onChange }: Props) {
  const [fileLabel, setFileLabel] = useState<string | null>(null);
  const readFile = async (f: File | undefined) => {
    if (!f) return;
    if (f.size > MAX_FILE_BYTES) return setFileLabel("File is larger than 1 MB");
    setFileLabel(f.name);
    onChange(await f.text());
  };
  return (
    <Tabs defaultValue="paste">
      <TabsList>
        <TabsTrigger value="paste">Paste</TabsTrigger>
        <TabsTrigger value="file">Choose file</TabsTrigger>
      </TabsList>
      <TabsContent value="paste">
        <div className="overflow-hidden rounded-lg border text-xs">
          <Suspense fallback={<div className="h-[220px]" />}>
            <CodeMirror
              value={text}
              onChange={onChange}
              height="220px"
              placeholder={"DATABASE_URL=postgres://...\nAPI_KEY=sk_live_..."}
              basicSetup={{ foldGutter: false, autocompletion: false, highlightActiveLine: false }}
            />
          </Suspense>
        </div>
      </TabsContent>
      <TabsContent value="file">
        <label className="flex h-[220px] cursor-pointer flex-col items-center justify-center gap-2 rounded-lg border border-dashed text-sm text-muted-foreground hover:bg-muted/40">
          <FileUp className="size-6" />
          {fileLabel ? <span className="font-mono text-foreground">{fileLabel}</span> : "Click to choose a .env file"}
          <input type="file" className="hidden" onChange={(e) => void readFile(e.target.files?.[0])} />
        </label>
      </TabsContent>
    </Tabs>
  );
}
