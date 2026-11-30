'use client';

import { Field, FieldError, FieldLabel } from '@/components/shadcn/field';
import { InputGroup, InputGroupAddon, InputGroupInput, InputGroupText } from '@/components/shadcn/input-group';
import useDomain from '@/hooks/useDomain';

// LocalPartInput is a Formik field for the part of a new address before the @, shown followed by the domain
export default function LocalPartInput({ formik, name = 'local_part', label = 'Email address', ...props }) {
    const { data: domain } = useDomain();
    const error = formik.touched[name] && formik.errors[name];

    return (
        <Field data-invalid={Boolean(error)}>
            <FieldLabel htmlFor={name}>{label}</FieldLabel>
            <InputGroup>
                <InputGroupInput
                    id={name}
                    name={name}
                    value={formik.values[name]}
                    onChange={formik.handleChange}
                    onBlur={formik.handleBlur}
                    aria-invalid={Boolean(error)}
                    autoComplete="off"
                    {...props}
                />
                <InputGroupAddon align="inline-end">
                    <InputGroupText>@{domain.name}</InputGroupText>
                </InputGroupAddon>
            </InputGroup>
            {
                error
                    ? <FieldError>{error}</FieldError>
                    : null
            }
        </Field>
    );
}