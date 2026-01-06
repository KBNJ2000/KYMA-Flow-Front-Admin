import { useEffect, useMemo, useState } from "react";
import { listDepartments, createDepartment, deleteDepartment } from "../../services/departmentService";
import type { Department, CreateDepartmentInput } from "../../GQL/models/department";

import "./dep-management.css";
import { ConfirmationModal } from "../../components/confirmation-modal/confirmation-modal";
import { FilterBar } from "../../components/filter-bar/filter-bar";
import { DataTable } from "../../components/data-table/data-table";

export const DepManagement = () => {
  const [departments, setDepartments] = useState<Department[]>([]);

  const [loading, setLoading] = useState(true);
  const [deleteOu, setDeleteOu] = useState<string | null>(null);
  const [deleting, setDeleting] = useState(false);

  const [search, setSearch] = useState("");

  const fetchDepartments = async () => {
    setLoading(true);
    try {
      const data = await listDepartments();
      setDepartments(data);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchDepartments();
  }, []);



  const handleCreateClick = async () => {
    const ou = window.prompt("Enter department OU (unique)");
    if (!ou) return;
    const description = window.prompt("Enter description") || undefined;
    const manager = window.prompt("Enter manager (uid)") || undefined;

    const input: CreateDepartmentInput = { ou, description, manager };
    await createDepartment(input);
    fetchDepartments();
  };

  const handleEdit = async (d: Department) => {
    const description = window.prompt("Description", d.description || "") || undefined;
    const manager = window.prompt("Manager (uid)", d.manager || "") || undefined;

    const input: CreateDepartmentInput = { ou: d.ou, description, manager };
    await createDepartment(input);
    fetchDepartments();
  };

  const handleDelete = (ou: string) => {
    setDeleteOu(ou);
  };

  const confirmDelete = async () => {
    if (!deleteOu) return;
    setDeleting(true);
    try {
      await deleteDepartment(deleteOu);
      fetchDepartments();
    } finally {
      setDeleting(false);
      setDeleteOu(null);
    }
  };

  const filteredDepartments = useMemo(() =>
    departments.filter(d => !search || d.ou.toLowerCase().includes(search.toLowerCase()) || (d.description || "").toLowerCase().includes(search.toLowerCase()))
  , [departments, search]);

  return (
    <div className="users-page">

      <div className="users-page-title">
        <h1>Departments</h1>
        <p>Manage all departments.</p>
      </div>

        <FilterBar
            filters={[
              {
                key: "search",
                type: "text",
                placeholder: "Search by name",
                value: search,
                onChange: setSearch,
              },
            ]}
            actions={
              <button className="create-btn" onClick={handleCreateClick}>
                + Add Department
              </button>
            }
          />

 <div className="table-wrapper">
<DataTable<Department & { uid: string }>
  data={filteredDepartments.map(d => ({ ...d, uid: d.ou }))}
  loading={loading}
  page={1}
  pageSize={filteredDepartments.length || 1}
  total={filteredDepartments.length}
  onPageChange={() => {}}
  columns={[
    { key: "ou", header: "OU", sortable: true },
    {
      key: "manager",
      header: "Manager",
      sortable: true,
      render: (u: any) => `${u.manager || ""} ${u.dn || ""}`,
    },
    { key: "description", header: "Description", sortable: true },
  ]}
  onEdit={(row) => handleEdit(row)}
  onDelete={(row) => handleDelete(row.ou)}
  />

</div>

      
      {deleteOu && (
        <ConfirmationModal
          message="Are you sure you want to delete this department? This action cannot be undone."
          onCancel={() => setDeleteOu(null)}
          onConfirm={confirmDelete}
          loading={deleting}
        />
      )}

    </div>
  );
};
