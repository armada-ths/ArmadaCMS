import { Create, CreateProps, SimpleForm, TextInput } from "react-admin";
import { MarkdownInput } from "../shared/MarkdownInput";

export const TeamCreate = (props: CreateProps) => {
  return (
    <Create {...props}>
      <SimpleForm>
        <TextInput label="Team name" source="team_name" />
        <TextInput label="Team name (Swedish)" source="team_name_sv" />
        <MarkdownInput
          source="recruitmentDescription"
          label="Recruitment description (English)"
          enableImageFeatures={false}
        />
        <MarkdownInput
          source="recruitmentDescriptionSv"
          label="Recruitment description (Swedish)"
          enableImageFeatures={false}
        />
      </SimpleForm>
    </Create>
  );
};
