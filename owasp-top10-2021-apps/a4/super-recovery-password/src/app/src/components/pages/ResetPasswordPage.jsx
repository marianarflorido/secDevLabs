import React, { useEffect } from 'react';
import { useSearchParams, useNavigate } from 'react-router-dom';
import ChangePassword from '../forms/ChangePassword'; // Ajuste o caminho se necessário

const ResetPasswordPage = () => {
  const [searchParams] = useSearchParams();
  const navigate = useNavigate();

  useEffect(() => {
    // 1. Pega o token da URL (ex: /reset-password?token=...)
    const token = searchParams.get('token');

    if (token) {
      // 2. Salva o token na sessionStorage para o componente ChangePassword usar
      sessionStorage.setItem('recovery_token', token);
    } else {
      // Se não houver token, redireciona para o login ou exibe um erro
      console.error("Nenhum token de recuperação encontrado na URL.");
      navigate('/login');
    }
  }, [searchParams, navigate]);

  // 3. Renderiza o formulário que permite ao usuário digitar a nova senha
  return <ChangePassword />;
};

export default ResetPasswordPage;