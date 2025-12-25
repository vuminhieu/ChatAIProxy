import type { Model } from '../hooks/useChat';

interface Props {
  models: Model[];
  selectedModel: string;
  onSelect: (model: string) => void;
}

export function ModelSelector({ models, selectedModel, onSelect }: Props) {
  return (
    <select
      value={selectedModel}
      onChange={(e) => onSelect(e.target.value)}
      className="px-3 py-2 rounded-lg border border-gray-300 dark:border-gray-600
                 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100
                 focus:outline-none focus:ring-2 focus:ring-blue-500
                 text-sm cursor-pointer"
    >
      {models.length > 0 ? (
        models.map((model) => (
          <option key={model.id} value={model.id}>
            {model.id}
          </option>
        ))
      ) : (
        <option value={selectedModel}>{selectedModel}</option>
      )}
    </select>
  );
}
