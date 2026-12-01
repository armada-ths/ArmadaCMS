import { SelectInput } from "react-admin";

export const recruitmentTypeChoices = [
  { id: "host", name: "Host" },
  { id: "ot", name: "Operations Team (OT)" },
  { id: "pg", name: "Project Group (PG)" },
];

export const recruitmentTypeLabel = "Page variant";
export const recruitmentTypeEmptyLabel = "Not set";

export function RecruitmentTypeInput() {
  return (
    <SelectInput
      source="recruitmentType"
      label={recruitmentTypeLabel}
      choices={recruitmentTypeChoices}
      emptyText={recruitmentTypeEmptyLabel}
      parse={(value) => (value === "" ? null : value)}
      translateChoice={false}
    />
  );
}
