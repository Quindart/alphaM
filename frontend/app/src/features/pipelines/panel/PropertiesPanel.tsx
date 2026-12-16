import type { ReactNode } from "react";
import type { NodeTypeDef } from "../api/catalog";
import { usePipelineStore } from "../graph/store";
import { SchemaForm } from "./SchemaForm";

type Props = {
  catalog: NodeTypeDef[];
  onOpenProvider?: (provider: string) => void;
  preview?: ReactNode;
};

export function PropertiesPanel({ catalog, onOpenProvider, preview }: Props) {
  const selectedId = usePipelineStore((s) => s.selectedId);
  const node = usePipelineStore((s) => s.nodes.find((n) => n.id === s.selectedId));
  const updateConfig = usePipelineStore((s) => s.updateConfig);
  const removeNode = usePipelineStore((s) => s.removeNode);
  const def = node ? catalog.find((c) => c.type === node.type) : undefined;

  if (!selectedId || !node) {
    return <aside className="p-3 text-sm text-text-muted">Chọn một node để xem thuộc tính</aside>;
  }
  if (!def) {
    return <aside className="p-3 text-sm text-down">Không tìm thấy loại node {node.type}</aside>;
  }
  return (
    <aside className="flex flex-col gap-3 p-3 text-text">
      <h3 className="text-sm font-medium">{def.label}</h3>
      <SchemaForm key={node.id} schema={def.config_schema} value={node.config} onChange={(cfg) => updateConfig(node.id, cfg)} />
      {def.provider && onOpenProvider && (
        <button type="button" className="self-start text-sm underline" onClick={() => onOpenProvider(def.provider as string)}>Cấu hình nguồn</button>
      )}
      {preview}
      <button type="button" className="self-start text-sm text-down" onClick={() => removeNode(node.id)}>Xóa node</button>
    </aside>
  );
}
