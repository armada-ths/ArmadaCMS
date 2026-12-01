import { ResourceList } from "../ResourceList";
import {
  DateField,
  Datagrid,
  DeleteButton,
  EditButton,
  ListProps,
  SelectField,
  TextField,
} from "react-admin";
import {
  recruitmentTypeChoices,
  recruitmentTypeEmptyLabel,
  recruitmentTypeLabel,
} from "./RecruitmentTypeInput";

export const RecruitmentPeriodList = (props: ListProps) => (
  <ResourceList {...props}>
    <Datagrid>
      <TextField source="id" />
      <TextField source="name" />
      <SelectField
        source="recruitmentType"
        label={recruitmentTypeLabel}
        choices={recruitmentTypeChoices}
        emptyText={recruitmentTypeEmptyLabel}
        translateChoice={false}
      />
      <TextField source="link" />
      <DateField source="startDate" showTime={false} />
      <DateField source="endDate" showTime={false} />
      <EditButton />
      <DeleteButton />
    </Datagrid>
  </ResourceList>
);
