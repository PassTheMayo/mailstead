import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/shadcn/field';
import { Input } from '@/components/shadcn/input';

// FormInput is a labelled input bound to a Formik field, showing the field's error once it has been touched
export default function FormInput({
    formik,
    name,
    label,
    description = null,
    type = 'text',
    ...props
}) {
    const error = formik.touched[name] && formik.errors[name];

    return (
        <Field data-invalid={Boolean(error)}>
            <FieldLabel htmlFor={name}>{label}</FieldLabel>
            <Input
                id={name}
                name={name}
                type={type}
                value={formik.values[name]}
                onChange={formik.handleChange}
                onBlur={formik.handleBlur}
                aria-invalid={Boolean(error)}
                {...props}
            />
            {
                description
                    ? <FieldDescription>{description}</FieldDescription>
                    : null
            }
            {
                error
                    ? <FieldError>{error}</FieldError>
                    : null
            }
        </Field>
    );
}