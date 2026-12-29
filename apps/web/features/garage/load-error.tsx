import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { errorText } from "@/lib/api-client";

export function LoadError({ title, error, retrying, onRetry }: {
  title: string;
  error: unknown;
  retrying: boolean;
  onRetry: () => void;
}) {
  return (
    <Alert title={title} action={<Button className="min-h-11" size="sm" variant="secondary" loading={retrying} onClick={onRetry}>Повторить</Button>}>
      {errorText(error)}
    </Alert>
  );
}
