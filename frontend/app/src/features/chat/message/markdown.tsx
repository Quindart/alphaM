import Markdown from "react-markdown";
import remarkGfm from "remark-gfm";

/** Model text: GFM, no raw HTML (react-markdown escapes it), links open in a new tab. */
export function MarkdownText({ md }: { md: string }) {
  return (
    <div className="chat-md">
      <Markdown remarkPlugins={[remarkGfm]}
        components={{ a: ({ href, children }) => <a href={href} target="_blank" rel="noreferrer noopener">{children}</a> }}>
        {md}
      </Markdown>
    </div>
  );
}
