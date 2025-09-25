// FormRegisterEmail.jsx

import React, { useState } from "react";
import { useNavigate } from "react-router-dom";
import FormInput from "../inputs/FormInput";
import FormTitle from "../titles/FormTitle";
import FormButton from "../buttons/FormButton";
// Importe o serviço correto
import { ConfirmRegisterService } from "../../services/requests";

const FormRegisterEmail = (props) => {
  const [token, setToken] = useState("");
  const navigate = useNavigate();

  const handleSubmit = async (e) => {
    e.preventDefault();

    const { login } = props; // Só precisamos do login vindo das props

    if (!token) {
        props.setMessage("Token is required.");
        props.setRegisterStatus(false);
        props.setState("register"); // Volta para a tela inicial se precisar preencher tudo de novo
        return;
    }

    try {
      // Chama o serviço de confirmação com login e token
      const confirmResponse = await ConfirmRegisterService({
        login,
        token,
      });

      if (confirmResponse.message === "success") {
        navigate("/login", { state: { msg: "User registered successfully!" } });
      } else {
        // Se o token estiver errado ou ocorrer outro problema
        props.setMessage(
          confirmResponse.message || "Invalid token or an error occurred. Please try again."
        );
        props.setRegisterStatus(false);
        props.setState("register"); // Envia o usuário de volta para o início do fluxo
      }
    } catch (err) {
      console.error("Error on register confirmation:", err);
      props.setMessage("Unexpected error occurred. Try again later.");
      props.setRegisterStatus(false);
      props.setState("register");
    }
  };

  return (
    <form method="POST" onSubmit={handleSubmit}>
      <FormTitle title="Validate email" />
      <p>A token was sent to your email. Please enter it below.</p>
      <FormInput
        placeholder="Token"
        type="text"
        setValue={setToken}
        value={token}
      />
      <FormButton type="submit" text="Register" />
    </form>
  );
};

export default FormRegisterEmail;