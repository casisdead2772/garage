import { Combobox } from "@/components/ui/combobox";
import { Field, Input } from "@/components/ui/field";
import { useWorks, workOptions, type DictionaryWork } from "./dictionary";

/** Optional work from the dictionary and the title, which stays free text. */
export function WorkField({ workId, title, titleLabel, placeholder, onChange, onPick }: {
  workId: string;
  title: string;
  titleLabel: string;
  placeholder: string;
  onChange: (values: { workId: string; title: string }) => void;
  /** Called with a chosen work, so that the form can suggest an interval. */
  onPick: (work: DictionaryWork) => void;
}) {
  const works = useWorks();

  function pick(id: string) {
    const work = works.find((item) => item.id === id);
    const previous = works.find((item) => item.id === workId);
    // The driver's own title stays.
    const own = title.trim() !== "" && title !== previous?.name_ru;
    onChange({ workId: id, title: own ? title : work?.name_ru ?? "" });
    if (work) onPick(work);
  }

  return (
    <div className="grid gap-4 sm:grid-cols-2">
      <Field label="Вид работы" hint="Необязательно. По нему находим напоминание и сервисы.">
        <Combobox options={workOptions(works)} value={workId} onChange={({ value }) => { if (value !== workId) pick(value); }} placeholder="Начните вводить" emptyText="Нет в списке. Просто впишите название" />
      </Field>
      <Field label={titleLabel}>
        <Input value={title} onChange={(event) => onChange({ workId, title: event.target.value })} maxLength={200} placeholder={placeholder} required />
      </Field>
    </div>
  );
}
